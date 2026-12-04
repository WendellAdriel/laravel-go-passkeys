# The service API

- [Introduction](#introduction)
- [Reaching the service](#reaching-the-service)
- [Registering a passkey](#registering-a-passkey)
- [Verifying a passkey](#verifying-a-passkey)
- [Listing and deleting passkeys](#listing-and-deleting-passkeys)

## Introduction

The package's routes call a service that you may also call from your own handlers. Use it when the routes don't fit, such as a multi-step sign-in that checks a passkey before a second factor, or an API with its own request shapes. The service runs the same checks, stores the same data, and dispatches the same events as the routes.

## Reaching the service

`passkeys.From` returns the service installed on the application, for your user model:

```go
service := passkeys.From[models.User](r)
```

The ceremonies keep their options in the session, so the routes that call them need the web middleware group.

## Registering a passkey

Registration takes two requests. The first returns the options the browser passes to the device:

```go
func Options(r *web.Request) *web.Response {
	options, err := passkeys.From[models.User](r).RegistrationOptions(r, r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"options": options})
}
```

The second stores the credential the device created. Bind the credential as a map, since `r.Bind` reads a `json.RawMessage` field as a list of bytes, and encode it again for `Store`:

```go
type StorePasskey struct {
	Name       string         `json:"name"`
	Credential map[string]any `json:"credential"`
}

func Store(r *web.Request) *web.Response {
	form, err := r.Bind[StorePasskey]()
	if err != nil {
		return web.Fail(err)
	}
	credential, err := json.Marshal(form.Credential)
	if err != nil {
		return web.Fail(err)
	}

	passkey, err := passkeys.From[models.User](r).Store(r, r.User[models.User](), form.Name, credential)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(passkey)
}
```

`Store` returns an [`*passkeys.Error`](../reference/errors.md) for a credential it refuses, which `web.Fail` renders as a `422` on the `credential` field.

## Verifying a passkey

Verification also takes two requests. `VerificationOptions` and `Verify` take the user to verify, or `nil` to accept a passkey of any user, as a login does:

```go
options, err := passkeys.From[models.User](r).VerificationOptions(r, nil)
```

```go
user, passkey, err := passkeys.From[models.User](r).Verify(r, nil, credential)
if err != nil {
	return web.Fail(err)
}
```

`Verify` returns the passkey's user and the passkey, updates its signature counter and `last_used_at`, and dispatches `Verified`. It doesn't sign the user in, so your handler decides what happens next, such as asking for a one-time code before calling `auth.Login`.

## Listing and deleting passkeys

`List` returns a user's passkeys, and `Delete` deletes one. `Delete` returns `passkeys.ErrNotOwner`, which renders as `403 Forbidden`, for a passkey of another user:

```go
list, err := service.List(r, user)

err = service.Delete(r, user, &list[0])
```
