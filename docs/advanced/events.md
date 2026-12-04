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

Like other listeners, they run after the database transaction that dispatched the event commits.

## Available events

Each event has the `User` it happened to and the `Passkey`:

| Event | Dispatched after |
| --- | --- |
| `passkeys.Registered[U]` | A user adds a passkey. |
| `passkeys.Verified[U]` | A user logs in or confirms with a passkey, and the package stores its new counter. |
| `passkeys.Deleted[U]` | A user deletes a passkey. The `Passkey` no longer exists in the database. |
