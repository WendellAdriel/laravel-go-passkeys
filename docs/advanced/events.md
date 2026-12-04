# Events

- [Introduction](#introduction)
- [Listening for events](#listening-for-events)
- [Available events](#available-events)

## Introduction

The package dispatches an event after each change to a user's passkeys, so your application can react without changing the routes. A common use is emailing the user when a passkey is added to their account.

## Listening for events

The events are generic over your user model. Register a listener for them in your application's `Listeners`, as you do for your own events:

```go
laravel.Options{
	Listeners: []laravel.Listener{
		laravel.Listen(func(ctx context.Context, e passkeys.Registered[models.User]) error {
			return mail.Send(ctx, mails.PasskeyAdded{User: e.User, Passkey: e.Passkey})
		}),
	},
}
```

The package dispatches the events outside any database transaction, after the change is saved, so listeners run during the request. A listener that returns an error fails the route, even though the passkey was already stored, verified, or deleted. For slow or fallible work, such as sending email, queue it with `laravel.ListenQueued`.

## Available events

Each event has the `User` it happened to and the `Passkey`:

| Event | Dispatched after |
| --- | --- |
| `passkeys.Registered[U]` | A user adds a passkey. |
| `passkeys.Verified[U]` | A passkey verifies and the package stores its new counter, for a login, a confirmation, or a `Verify` call. On a login, it fires before [`AuthorizeLogin`](customizing-responses.md#login-checks), so it fires for logins that check refuses too. |
| `passkeys.Deleted[U]` | A user deletes a passkey. The `Passkey` no longer exists in the database. |
