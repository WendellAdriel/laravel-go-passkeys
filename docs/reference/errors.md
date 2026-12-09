# Errors

- [Introduction](#introduction)
- [Passkey errors](#passkey-errors)
- [Other responses](#other-responses)
- [Checking errors in Go](#checking-errors-in-go)

## Introduction

The package refuses a passkey with a `*passkeys.Error`. Passed to `web.Fail`, it renders as a failed form does: JSON requests get `422 Unprocessable Entity` with the message on the `credential` field, and browsers go back with it flashed as an error. The messages match the PHP package's.

## Passkey errors

| Error | Message | Returned when |
| --- | --- | --- |
| `ErrInvalidCredential` | Invalid credential format. | The credential isn't shaped like a passkey's. |
| `ErrRegistrationExpired` | Passkey registration session expired. Please try again. | The session has no registration options, such as on a second attempt with the same options. |
| `ErrVerificationExpired` | Passkey verification session expired. Please try again. | The session has no verification options. |
| `ErrRegistrationFailed` | Unable to register passkey. Please try again. | The new passkey doesn't answer its options, such as one created for another site. |
| `ErrAlreadyRegistered` | Unable to register this passkey. | The passkey is registered already. |
| `ErrNotRecognized` | Passkey not recognized. It may have been removed from your account. | No user has the passkey, or it belongs to someone other than the user confirming. |
| `ErrVerificationFailed` | Unable to verify passkey. Please try again. | The signature doesn't verify, or the counter shows a cloned passkey. |
| `ErrUnusable` | This passkey can no longer be used. Please remove it from your account and register a new one. | The device returns another user handle than the one it registered. |
| `ErrLoginDenied` | Unable to sign in with this account. | [`AuthorizeLogin`](../advanced/customizing-responses.md#login-checks) returned `false`. |

## Other responses

| Status | Returned when |
| --- | --- |
| `401 Unauthorized` | A guest sends a JSON request to a route that needs a signed-in user. Browsers go to the route named `login` instead, when the application has one. |
| `403 Forbidden` | A user deletes another user's passkey (`ErrNotOwner`), or a `POST` or `DELETE` request fails Laravel Go's CSRF check. A CSRF failure carries the `X-CSRF-Error: token-mismatch` header. |
| `404 Not Found` | The passkey to delete doesn't exist. |
| `423 Locked` | The user hasn't [confirmed](../basics/confirming-identity.md) recently. The message is "Password confirmation required.". |
| `429 Too Many Requests` | The client went over the [throttle](../advanced/routes.md#throttling). |

## Checking errors in Go

The errors are values, so you may compare them with `errors.Is` when you call the [service API](../advanced/service-api.md):

```go
_, _, err := passkeys.From[models.User](r).Verify(r, nil, credential)
if errors.Is(err, passkeys.ErrNotRecognized) {
	// Offer a password login instead...
}
```
