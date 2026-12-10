<div align="center">
    <img src="https://github.com/WendellAdriel/laravel-go-passkeys/raw/main/docs/public/icon.png" alt="Passkeys for Laravel Go" height="160"/>
    <p>
        <h1>Passkeys for Laravel Go</h1>
        Passkeys for Laravel Go
    </p>
</div>

<p align="center">
    <a href="https://pkg.go.dev/github.com/WendellAdriel/laravel-go-passkeys"><img src="https://img.shields.io/badge/go.dev-reference-00ADD8?logo=go&logoColor=white&style=flat-square" alt="Go Reference"></a>
    <a href="https://github.com/WendellAdriel/laravel-go-passkeys/tags"><img src="https://img.shields.io/github/v/tag/WendellAdriel/laravel-go-passkeys?label=version&style=flat-square" alt="Version"></a>
    <a href="https://github.com/WendellAdriel/laravel-go-passkeys/blob/main/go.mod"><img src="https://img.shields.io/github/go-mod/go-version/WendellAdriel/laravel-go-passkeys?style=flat-square" alt="Go version"></a>
    <a href="https://github.com/WendellAdriel/laravel-go-passkeys/actions"><img alt="GitHub Workflow Status (main)" src="https://img.shields.io/github/actions/workflow/status/WendellAdriel/laravel-go-passkeys/checks.yml?branch=main&label=Checks&style=flat-square"></a>
    <a href="https://laravel-go-passkeys.wendelladriel.com"><img src="https://img.shields.io/badge/docs-website-blue?logo=readthedocs&style=flat-square" alt="Documentation"></a>
    <a href="LICENSE.md"><img src="https://img.shields.io/github/license/WendellAdriel/laravel-go-passkeys?style=flat-square" alt="License"></a>
</p>

Passkeys for Laravel Go adds passwordless sign-in with passkeys (WebAuthn) to a [Laravel Go](https://go.laravel.com) application. It serves the same routes and responses as Laravel's PHP [passkeys server](https://github.com/laravel/passkeys-server), so the [`@laravel/passkeys`](https://www.npmjs.com/package/@laravel/passkeys) JavaScript client works with it unchanged.

## Installation

You can install the package with `go get`:

```bash
go get github.com/WendellAdriel/laravel-go-passkeys
```

Then list it in your application's packages with your user model, and run the migrations:

```go
laravel.Options{
	Packages: []laravel.Package{passkeys.New[models.User]()},
}
```

```bash
laravel migrate
```

The package reads its settings from `APP_URL` and `APP_KEY`, and registers its routes in the web group.

## Usage

Install the JavaScript client in your frontend:

```bash
npm install @laravel/passkeys
```

A signed-in user adds a passkey, and a guest signs in with it:

```js
import { Passkeys } from '@laravel/passkeys'

await Passkeys.register({ name: 'MacBook Pro' })

const { redirect } = await Passkeys.verify({ remember: true })
window.location.href = redirect
```

Adding and deleting a passkey needs a recent confirmation. Users confirm with a passkey they have, or your password confirmation marks them confirmed:

```go
passkeys.MarkConfirmed(r)
```

Handlers reach the package with `passkeys.From` to list a user's passkeys:

```go
list, err := passkeys.From[models.User](r).List(r, r.User[models.User]())
```

Access the full documentation [here](https://laravel-go-passkeys.wendelladriel.com).

## Changelog

Please see the [changelog](https://laravel-go-passkeys.wendelladriel.com/getting-started/changelog) for more information on what has changed recently.

## Contributing

Thank you for considering contributing to Passkeys for Laravel Go! You can read the contribution guide [here](.github/CONTRIBUTING.md).

## Security Vulnerabilities

Please review [our security policy](.github/SECURITY.md) on how to report security vulnerabilities.

## Credits

- [Wendell Adriel](https://github.com/WendellAdriel)
- [Laravel Passkeys](https://github.com/laravel/passkeys-server), which this package ports
- [go-webauthn](https://github.com/go-webauthn/webauthn), which runs the WebAuthn ceremonies
- [All Contributors](../../contributors)

## License

Passkeys for Laravel Go is open-sourced software licensed under the [MIT license](LICENSE.md).
