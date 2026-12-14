package passkeys

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/protocol/webauthncose"
	"github.com/go-webauthn/webauthn/webauthn"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

// registrationKey is the session key of the registration the browser runs.
const registrationKey = "passkey.registration_options"

// errNoUserHandleSecret is a registration without the secret that signs the
// new passkey's user handle.
var errNoUserHandleSecret = errors.New("passkeys have no user handle secret: set PASSKEYS_USER_HANDLE_SECRET or APP_KEY, such as with laravel key:generate")

// RegistrationOptions returns the options the browser needs to create a
// passkey for user, and remembers them in r's session for [Passkeys.Store].
// The options exclude user's passkeys, so an authenticator can't register
// twice, and ask for a discoverable passkey that verifies the user, signed
// with ES256 or RS256. It fails without [Config.UserHandleSecret].
func (p *Passkeys[U]) RegistrationOptions(r *web.Request, user *U) (json.RawMessage, error) {
	if p.config.UserHandleSecret == "" {
		return nil, errNoUserHandleSecret
	}
	passkeys, err := p.List(r, user)
	if err != nil {
		return nil, err
	}
	excluded := make([]protocol.CredentialDescriptor, 0, len(passkeys))
	for _, passkey := range passkeys {
		excluded = append(excluded, protocol.CredentialDescriptor{Type: protocol.PublicKeyCredentialType, CredentialID: passkey.Credential.V.ID})
	}

	creation, session, err := p.webauthn.BeginRegistration(p.account(user),
		webauthn.WithExclusions(excluded),
		webauthn.WithCredentialParameters([]protocol.CredentialParameter{
			{Type: protocol.PublicKeyCredentialType, Algorithm: webauthncose.AlgES256},
			{Type: protocol.PublicKeyCredentialType, Algorithm: webauthncose.AlgRS256},
		}),
	)
	if err != nil {
		return nil, err
	}

	return remember(r, registrationKey, session, creation.Response)
}

// Store checks credential, the passkey the browser created from
// [Passkeys.RegistrationOptions], and stores it for user under name. It
// returns an [*Error] for a credential it refuses, and dispatches
// [Registered] once the passkey is stored.
func (p *Passkeys[U]) Store(r *web.Request, user *U, name string, credential json.RawMessage) (*Passkey, error) {
	if !wellFormed(credential) {
		return nil, ErrInvalidCredential
	}
	parsed, err := protocol.ParseCredentialCreationResponseBytes(credential)
	if err != nil {
		return nil, ErrRegistrationFailed
	}
	session, ok := recall(r, registrationKey)
	if !ok {
		return nil, ErrRegistrationExpired
	}

	created, err := p.webauthn.CreateCredential(p.account(user), session, parsed)
	if err != nil {
		return nil, ErrRegistrationFailed
	}
	passkey := Passkey{
		UserID:       userID(user),
		Name:         name,
		CredentialID: encode(created.ID),
		Credential:   db.NewJSON(credentialFrom(created, p.userHandle(user))),
	}
	registered, err := model.Query[Passkey]().Where("credential_id", "=", passkey.CredentialID).Exists(r)
	switch {
	case err != nil:
		return nil, err
	case registered:
		return nil, ErrAlreadyRegistered
	}
	if err := model.Create(r, &passkey); err != nil {
		// Another request may have stored the same passkey since the check
		// above, which the credential_id unique index refuses. This assumes no
		// model.Created listener writes to another unique column.
		if db.IsUniqueViolation(err) {
			return nil, ErrAlreadyRegistered
		}

		return nil, err
	}

	return &passkey, event.Dispatch(r, Registered[U]{User: user, Passkey: passkey})
}

// List returns user's passkeys.
func (p *Passkeys[U]) List(ctx context.Context, user *U) ([]Passkey, error) {
	return model.Query[Passkey]().Where("user_id", "=", userID(user)).OrderBy("id").Get(ctx)
}

// Delete deletes user's passkey and dispatches [Deleted]. It returns
// [ErrNotOwner] for a passkey that belongs to another user.
func (p *Passkeys[U]) Delete(ctx context.Context, user *U, passkey *Passkey) error {
	if passkey.UserID != userID(user) {
		return ErrNotOwner
	}
	if err := model.Delete(ctx, passkey); err != nil {
		return err
	}

	return event.Dispatch(ctx, Deleted[U]{User: user, Passkey: *passkey})
}

// account returns user as the WebAuthn ceremonies see it.
func (p *Passkeys[U]) account(user *U) account {
	return account{handle: p.userHandle(user), name: username(user), displayName: displayName(user)}
}

// remember keeps session in r's session under key, and returns options for
// the browser.
func remember(r *web.Request, key string, session *webauthn.SessionData, options any) (json.RawMessage, error) {
	stored, err := json.Marshal(session)
	if err != nil {
		return nil, err
	}
	r.Session().Put(key, string(stored))

	return json.Marshal(options)
}

// wellFormed reports whether credential has the shape of a public key
// credential, whichever ceremony made it.
func wellFormed(credential json.RawMessage) bool {
	var shape struct {
		ID       string         `json:"id"`
		RawID    string         `json:"rawId"`
		Type     string         `json:"type"`
		Response map[string]any `json:"response"`
	}

	return json.Unmarshal(credential, &shape) == nil &&
		shape.ID != "" && shape.RawID != "" && shape.Type == string(protocol.PublicKeyCredentialType) && shape.Response != nil
}

// recall takes the ceremony session r's session keeps under key, so each
// options serve one attempt.
func recall(r *web.Request, key string) (webauthn.SessionData, bool) {
	var session webauthn.SessionData
	stored, ok := r.Session().Pull[string](key)
	if !ok || stored == "" {
		return session, false
	}

	return session, json.Unmarshal([]byte(stored), &session) == nil
}
