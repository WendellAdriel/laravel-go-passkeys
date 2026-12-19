# Managing passkeys

- [Introduction](#introduction)
- [Adding a passkey](#adding-a-passkey)
- [Listing a user's passkeys](#listing-a-users-passkeys)
- [Showing the authenticator](#showing-the-authenticator)
- [Deleting a passkey](#deleting-a-passkey)

## Introduction

Users manage their passkeys from a settings page: they add one per device, see where each one lives, and delete the ones they no longer use. Adding and deleting a passkey both need a recent [confirmation](confirming-identity.md).

## Adding a passkey

The client adds a passkey for the signed-in user with `register`:

```js
await Passkeys.register({ name: 'Work laptop' })
```

The name is required and may have up to 255 characters. The package refuses a device that already holds a passkey for the user, and the client throws a `PasskeyExistsError` for it. Once the passkey is stored, the package dispatches [`Registered`](../advanced/events.md).

A JSON request gets the new passkey's ID and name:

```json
{ "status": "passkey-registered", "id": "1", "name": "Work laptop" }
```

A form post goes back to the previous page with `passkey-registered` flashed as `status`.

## Listing a user's passkeys

The client has no method to list passkeys, so your settings page reads them on the server with `List`:

```go
func Show(r *web.Request) *web.Response {
	list, err := passkeys.From[models.User](r).List(r, r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"passkeys": list})
}
```

`List` returns the passkeys in the order they were added. A `Passkey` encodes to JSON without its credential. Its `UserID` is a string, so it holds an integer ID, a UUID, or a ULID alike. An integer ID appears in base 10, so `user_id` is `"1"` in JSON where the PHP package sends `1`:

```json
{
  "id": 1,
  "user_id": "1",
  "name": "Work laptop",
  "credential_id": "aGVsbG8",
  "last_used_at": "2026-12-04T10:15:00Z",
  "created_at": "2026-12-01T09:00:00Z",
  "updated_at": "2026-12-04T10:15:00Z",
  "authenticator": "iCloud Keychain"
}
```

## Showing the authenticator

Each passkey records the model of the authenticator that holds it. `Authenticator` returns its name, such as iCloud Keychain or Google Password Manager, and `AuthenticatorIcon` returns its icon as a data URI for the `light` or `dark` theme:

```go
name := passkey.Authenticator()
icon := passkey.AuthenticatorIcon("dark")
```

Both return `""` for an authenticator the package doesn't know, such as a security key that hides its model. The names and icons come from the community [passkey-authenticator-aaguids](https://github.com/passkeydeveloper/passkey-authenticator-aaguids) list.

## Deleting a passkey

The client has no method to delete passkeys either. Send a `DELETE` request to `/user/passkeys/{passkey}` with the CSRF token:

```js
await fetch(`/user/passkeys/${passkey.id}`, {
  method: 'DELETE',
  headers: {
    Accept: 'application/json',
    'X-XSRF-TOKEN': decodeURIComponent(document.cookie.match(/XSRF-TOKEN=([^;]+)/)[1]),
  },
})
```

A user can delete only their own passkeys. Another user's passkey answers `403 Forbidden`, and an unknown ID answers `404 Not Found`. On success, the package dispatches [`Deleted`](../advanced/events.md), and a JSON request gets:

```json
{ "status": "passkey-deleted" }
```

A form post goes back to the previous page with `passkey-deleted` flashed as `status`. Deleting is the one route the throttle doesn't limit, as in the PHP package.
