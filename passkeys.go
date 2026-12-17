// Package passkeys adds passwordless sign-in with passkeys (WebAuthn) to a
// Laravel application. It registers routes for the @laravel/passkeys
// JavaScript client to create, use, and delete passkeys, and stores each
// passkey in a passkeys table that belongs to the application's users.
//
// Install it with your user type:
//
//	laravel.Options{
//		Packages: []laravel.Package{passkeys.New[models.User]()},
//	}
package passkeys

import (
	"context"
	"fmt"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
)

// Passkeys registers, verifies, and deletes passkeys for users of type U.
// Install it with laravel.Options.Packages and reach it with [From].
type Passkeys[U auth.Authenticatable] struct {
	configure []func(cfg *Config[U])
	config    Config[U]
	webauthn  *webauthn.WebAuthn
}

// New returns the package for users of type U, such as models.User. Each
// configure function changes the settings that the package read from the
// environment.
func New[U auth.Authenticatable](configure ...func(cfg *Config[U])) *Passkeys[U] {
	return &Passkeys[U]{configure: configure}
}

// From returns the Passkeys for users of type U installed on ctx's
// application.
func From[U auth.Authenticatable](ctx context.Context) *Passkeys[U] {
	return laravel.ServicesOf[*Passkeys[U]](ctx)
}

// Register installs the package in an application.
func (p *Passkeys[U]) Register(app *laravel.Registrar) error {
	p.config = configFrom[U](app.Env(), app.Config())
	for _, change := range p.configure {
		change(&p.config)
	}
	if err := p.config.check(); err != nil {
		return err
	}
	relyingParty, err := newWebAuthn(p.config)
	if err != nil {
		return err
	}
	p.webauthn = relyingParty

	app.Services(p)
	key, _ := userKeyOf[U]() // check reported an error already
	app.Migrations(migration(tableOf[U](), key))
	if p.config.Routes {
		app.Web(func(route *routing.Router, _ *config.Config) { p.Routes(route) })
	}

	return nil
}

// Config returns the settings the package uses.
func (p *Passkeys[U]) Config() Config[U] {
	return p.config
}

// newWebAuthn returns the relying party for cfg. Like Laravel's PHP passkeys
// package, it asks for discoverable passkeys that verify their user, from any
// authenticator, without attestation.
func newWebAuthn[U any](cfg Config[U]) (*webauthn.WebAuthn, error) {
	required := true
	timeout := webauthn.TimeoutConfig{Enforce: true, Timeout: cfg.Timeout, TimeoutUVD: cfg.Timeout}
	relyingParty, err := webauthn.New(&webauthn.Config{
		RPID:          cfg.RelyingPartyID,
		RPDisplayName: cfg.RelyingPartyID,
		RPOrigins:     cfg.AllowedOrigins,
		AuthenticatorSelection: protocol.AuthenticatorSelection{
			RequireResidentKey: &required,
			ResidentKey:        protocol.ResidentKeyRequirementRequired,
			UserVerification:   protocol.VerificationRequired,
		},
		AttestationPreference: protocol.PreferNoAttestation,
		Timeouts:              webauthn.TimeoutsConfig{Login: timeout, Registration: timeout},
	})
	if err != nil {
		return nil, fmt.Errorf("the passkey settings don't work: check PASSKEYS_RELYING_PARTY_ID and PASSKEYS_ALLOWED_ORIGINS: %w", err)
	}

	return relyingParty, nil
}
