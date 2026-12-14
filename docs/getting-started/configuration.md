# Configuration

- [Introduction](#introduction)
- [Environment variables](#environment-variables)
- [Overriding settings in code](#overriding-settings-in-code)
- [Settings in code](#settings-in-code)
- [Reading the settings](#reading-the-settings)

## Introduction

Passkeys for Laravel Go works without configuration. It binds passkeys to the host of `APP_URL`, accepts ceremonies from `APP_URL`, and signs user handles with `APP_KEY`. The environment variables below change those defaults for a deployment, and a configure function changes everything else in Go.

## Environment variables

| Variable | Default | Description |
| --- | --- | --- |
| `PASSKEYS_RELYING_PARTY_ID` | The host of `APP_URL` | The domain passkeys are bound to, such as `example.com`. |
| `PASSKEYS_ALLOWED_ORIGINS` | `APP_URL` | The origins that may complete a ceremony, separated by commas. |
| `PASSKEYS_USER_HANDLE_SECRET` | `APP_KEY` | The secret that signs the user handles of new passkeys. Without it, the application starts but can't add passkeys. |
| `PASSKEYS_TIMEOUT` | `60s` | How long the browser waits for the user, as a Go duration such as `90s`. |
| `PASSKEYS_REDIRECT` | `/` | Where a login goes when no page the user tried to visit is remembered. |

A passkey works on its relying party ID and every subdomain of it. To sign in on both `example.com` and `app.example.com`, set the ID to `example.com` and allow both origins:

```ini
PASSKEYS_RELYING_PARTY_ID=example.com
PASSKEYS_ALLOWED_ORIGINS=https://example.com,https://app.example.com
```

> [!NOTE]
> Each passkey keeps the user handle it was registered with, so rotating `APP_KEY` doesn't break existing passkeys. Passkeys registered after the rotation get a different handle for the same user, though. Set `PASSKEYS_USER_HANDLE_SECRET` to the old key before you rotate `APP_KEY` to keep every handle of a user the same.

## Overriding settings in code

You may pass configure functions to `passkeys.New`. Each one changes the settings after the package reads the environment, so code wins over environment variables:

```go
passkeys.New(func(cfg *passkeys.Config[models.User]) {
	cfg.Timeout = 2 * time.Minute
	cfg.Redirect = "/dashboard"
})
```

## Settings in code

These settings have no environment variable:

| Setting | Default | Description |
| --- | --- | --- |
| `Routes` | `true` | Registers the routes in the web group. Set it to `false` to [mount them yourself](../advanced/routes.md#mounting-the-routes-yourself). |
| `Throttle` | Six requests a minute | The middleware that limits every route except deleting a passkey. `nil` turns it off. |
| `ManagementMiddleware` | `RequireConfirmation{}` | The middleware on the routes that add and delete passkeys. `nil` removes it. |
| `AuthorizeLogin` | `nil` | Decides whether a user whose passkey verified may log in. See [Login checks](../advanced/customizing-responses.md#login-checks). |
| `LoginResponse` | `nil` | Replaces the response to a login. |
| `ConfirmationResponse` | `nil` | Replaces the response to a confirmation. |
| `RegistrationResponse` | `nil` | Replaces the response to a new passkey. |
| `DeletionResponse` | `nil` | Replaces the response to a deleted passkey. |

`Throttle` takes any middleware, so you may use the framework's throttles with their own limits and buckets:

```go
passkeys.New(func(cfg *passkeys.Config[models.User]) {
	cfg.Throttle = middleware.ThrottlePerMinute(20).WithBucket("passkeys")
})
```

## Reading the settings

The package returns its settings with `Config`:

```go
cfg := passkeys.From[models.User](r).Config()

if cfg.RelyingPartyID == "example.com" {
	// ...
}
```
