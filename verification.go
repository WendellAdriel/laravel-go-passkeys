package passkeys

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

// verificationKey is the session key of the verification the browser runs.
const verificationKey = "passkey.verification_options"

// VerificationOptions returns the options the browser needs to sign in with a
// passkey, and remembers them in r's session for [Passkeys.Verify]. With a nil
// user, the browser offers every passkey it holds for the site, as a login
// does. With a user, it offers only theirs, as confirming a password does.
func (p *Passkeys[U]) VerificationOptions(r *web.Request, user *U) (json.RawMessage, error) {
	if user == nil {
		assertion, session, err := p.webauthn.BeginDiscoverableLogin()
		if err != nil {
			return nil, err
		}

		return remember(r, verificationKey, session, assertion.Response)
	}

	passkeys, err := p.List(r, user)
	if err != nil {
		return nil, err
	}
	allowed := make([]protocol.CredentialDescriptor, 0, len(passkeys))
	for _, passkey := range passkeys {
		allowed = append(allowed, protocol.CredentialDescriptor{Type: protocol.PublicKeyCredentialType, CredentialID: passkey.Credential.V.ID})
	}
	assertion, session, err := p.webauthn.BeginDiscoverableLogin(webauthn.WithAllowedCredentials(allowed))
	if err != nil {
		return nil, err
	}
	// Verify checks that the passkey is the user's itself, so the session
	// needs no list of the user's credentials.
	session.AllowedCredentialIDs = nil

	return remember(r, verificationKey, session, assertion.Response)
}

// Verify checks credential, the passkey the browser signed with from
// [Passkeys.VerificationOptions], and returns the passkey's user and the
// passkey. With a nil user, any user's passkey verifies, as a login needs.
// With a user, it refuses a passkey of anyone else. It returns an [*Error] for a
// credential it refuses, and on success stores the passkey's new signature
// counter and dispatches [Verified]. Verify doesn't log the user in.
func (p *Passkeys[U]) Verify(r *web.Request, user *U, credential json.RawMessage) (*U, *Passkey, error) {
	if !wellFormed(credential) {
		return nil, nil, ErrInvalidCredential
	}
	parsed, err := protocol.ParseCredentialRequestResponseBytes(credential)
	if err != nil {
		return nil, nil, ErrVerificationFailed
	}
	session, ok := recall(r, verificationKey)
	if !ok {
		return nil, nil, ErrVerificationExpired
	}

	var passkey Passkey
	err = db.Transaction(r, func(ctx context.Context) error {
		passkey, err = model.Query[Passkey]().Where("credential_id", "=", encode(parsed.RawID)).LockForUpdate().First(ctx)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return ErrNotRecognized
		case err != nil:
			return err
		case user != nil && passkey.UserID != userID(user):
			return ErrNotRecognized
		}

		validated, err := p.validate(passkey.Credential.V, session, parsed)
		if err != nil {
			return err
		}
		if user == nil {
			found, err := model.Find[U](ctx, passkey.UserID)
			if err != nil {
				return err
			}
			user = &found
		}

		return model.Update(ctx, &passkey, db.Values{
			"credential":   db.NewJSON(passkey.Credential.V.used(validated)),
			"last_used_at": date.Now(ctx),
		})
	})
	if err != nil {
		return nil, nil, err
	}

	return user, &passkey, event.Dispatch(r, Verified[U]{User: user, Passkey: passkey})
}

// validate checks the signature in parsed against stored, and returns the
// credential with the authenticator's new counter and flags.
func (p *Passkeys[U]) validate(stored Credential, session webauthn.SessionData, parsed *protocol.ParsedCredentialAssertionData) (*webauthn.Credential, error) {
	owner := account{
		handle:      stored.UserHandle,
		credentials: []webauthn.Credential{stored.webauthn(parsed.Response.AuthenticatorData.Flags)},
	}
	_, validated, err := p.webauthn.ValidatePasskeyLogin(func([]byte, []byte) (webauthn.User, error) {
		return owner, nil
	}, session, parsed)
	switch {
	case err == nil && validated.Authenticator.CloneWarning:
		// A counter that didn't grow means another copy of the passkey signed since.
		return nil, ErrVerificationFailed
	case err == nil:
		return validated, nil
	case len(parsed.Response.UserHandle) > 0 && !bytes.Equal(parsed.Response.UserHandle, stored.UserHandle):
		return nil, ErrUnusable
	}

	return nil, ErrVerificationFailed
}
