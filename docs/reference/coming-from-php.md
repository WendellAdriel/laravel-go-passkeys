# Coming from PHP

- [Introduction](#introduction)
- [What stays the same](#what-stays-the-same)
- [Configuration](#configuration)
- [Code](#code)
- [What the Go package leaves out](#what-the-go-package-leaves-out)

## Introduction

Passkeys for Laravel Go ports [laravel/passkeys-server](https://github.com/laravel/passkeys-server). This page maps the PHP package's configuration and API to their Go counterparts, for developers who know the PHP package or move an application between the two.

## What stays the same

The browser and the database see no difference between the packages:

- The route paths, names, and middleware order, including which routes the throttle counts.
- The JSON responses, the `status` flash values, and every error message.
- The session keys of the ceremonies and of the confirmation, `auth.password_confirmed_at`.
- The `passkeys` table, the stored credential JSON, and the user handles, which are an HMAC of the users table and user ID.

## Configuration

| PHP `config/passkeys.php` | Go |
| --- | --- |
| `relying_party_id` | `PASSKEYS_RELYING_PARTY_ID` or `cfg.RelyingPartyID` |
| `allowed_origins` | `PASSKEYS_ALLOWED_ORIGINS` or `cfg.AllowedOrigins` |
| `user_handle_secret` | `PASSKEYS_USER_HANDLE_SECRET` or `cfg.UserHandleSecret` |
| `timeout` (milliseconds) | `PASSKEYS_TIMEOUT` or `cfg.Timeout` (a `time.Duration`) |
| `redirect` | `PASSKEYS_REDIRECT` or `cfg.Redirect` |
| `throttle` (`'throttle:6,1'`) | `cfg.Throttle` (a middleware) |
| `management_middleware` (`['password.confirm']`) | `cfg.ManagementMiddleware` (`RequireConfirmation{}`) |
| `middleware` (`['web']`) | The web group, or wherever you call [`Routes`](../advanced/routes.md#mounting-the-routes-yourself) |
| `guard` | The `auth.Session` guard of the user model |

## Code

| PHP | Go |
| --- | --- |
| `PasskeyUser` contract and `PasskeyAuthenticatable` trait | `auth.Authenticatable` and an integer or text `ID` field, with optional `PasskeyUsername` and `PasskeyDisplayName` methods |
| `Passkeys::ignoreRoutes()` | `cfg.Routes = false` |
| `Passkeys::authorizeLoginUsing(...)` | `cfg.AuthorizeLogin` |
| `PasskeyLoginResponse` and the other response contracts | `cfg.LoginResponse`, `cfg.ConfirmationResponse`, `cfg.RegistrationResponse`, `cfg.DeletionResponse` |
| `$user->passkeys` | `passkeys.From[models.User](r).List(r, user)` |
| `PasskeyRegistered`, `PasskeyVerified`, `PasskeyDeleted` | `passkeys.Registered[U]`, `passkeys.Verified[U]`, `passkeys.Deleted[U]` |
| `InvalidPasskeyException` | `*passkeys.Error`, compared with `errors.Is` |
| The `password.confirm` middleware | `passkeys.RequireConfirmation`, with `passkeys.MarkConfirmed` |

## What the Go package leaves out

- A custom passkey model. The PHP package's `usePasskeyModel` swaps the Eloquent model. In Go, the `Passkey` struct is fixed, and your own code reads extra columns with the model package.
- A guard setting. The routes use the `auth.Session` guard of the user model the package was installed with.
- A relying party name. Devices show the relying party ID as the name, as they do with the PHP package.
- A numeric `user_id`. `Passkey.UserID` is a string for every kind of user ID, so a passkey from `List` encodes an integer ID as `"1"` in JSON, where the PHP package sends `1`.
