# Responses and login checks

- [Introduction](#introduction)
- [Login checks](#login-checks)
- [Replacing responses](#replacing-responses)

## Introduction

The routes answer the way the PHP package does, so the JavaScript client can read them. When your application needs something else, such as refusing suspended accounts or sending administrators to their own page, the settings on this page change the answers without replacing the handlers.

## Login checks

`AuthorizeLogin` decides whether a user whose passkey verified may log in. It runs after the passkey checks and before the user is signed in:

```go
passkeys.New(func(cfg *passkeys.Config[models.User]) {
	cfg.AuthorizeLogin = func(r *web.Request, user *models.User, passkey *passkeys.Passkey) bool {
		return user.SuspendedAt == nil
	}
})
```

When it returns `false`, the login fails with `422` and "Unable to sign in with this account." on the `credential` field, and the user stays a guest. The passkey's counter and `last_used_at` are still updated, and `Verified` is still dispatched, since the passkey itself was valid. The PHP package does the same.

## Replacing responses

Each route that finishes a ceremony has a response setting. When one is set, the package calls it instead of building its own response:

| Setting | Called after | Default JSON response |
| --- | --- | --- |
| `LoginResponse` | A user logs in | `{"redirect": "..."}` |
| `ConfirmationResponse` | A user confirms | `{"redirect": "..."}` |
| `RegistrationResponse` | A passkey is stored | `{"status": "passkey-registered", "id": "...", "name": "..."}` |
| `DeletionResponse` | A passkey is deleted | `{"status": "passkey-deleted"}` |

For example, you may send administrators to their own page after a login:

```go
passkeys.New(func(cfg *passkeys.Config[models.User]) {
	cfg.LoginResponse = func(r *web.Request, user *models.User) *web.Response {
		to := "/dashboard"
		if user.IsAdmin {
			to = "/admin"
		}

		return web.JSON(map[string]string{"redirect": urls.To(r, to)})
	}
})
```

> [!WARNING]
> The client reads `redirect` from the login and confirmation responses, and expects JSON from every route. Keep that shape for requests that ask for JSON, or update your frontend to match.
