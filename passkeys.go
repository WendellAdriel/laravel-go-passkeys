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

	laravel "go.laravel.com"
)

// Passkeys registers, verifies, and deletes passkeys for users of type U.
// Install it with laravel.Options.Packages and reach it with [From].
type Passkeys[U any] struct {
	configure []func(cfg *Config[U])
	config    Config[U]
}

// New returns the package for users of type U, such as models.User. Each
// configure function changes the settings that the package read from the
// environment.
func New[U any](configure ...func(cfg *Config[U])) *Passkeys[U] {
	return &Passkeys[U]{configure: configure}
}

// From returns the Passkeys for users of type U installed on ctx's
// application.
func From[U any](ctx context.Context) *Passkeys[U] {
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

	app.Services(p)
	app.Migrations(migration(tableOf[U]()))

	return nil
}

// Config returns the settings the package uses.
func (p *Passkeys[U]) Config() Config[U] {
	return p.config
}
