package passkeys

// Registered is the event dispatched after a user registers a passkey.
// Listen to it with event.Listen:
//
//	event.Listen(func(ctx context.Context, e passkeys.Registered[models.User]) error {
//		return mail.Send(ctx, mails.PasskeyAdded{User: e.User, Passkey: e.Passkey})
//	})
type Registered[U any] struct {
	User    *U
	Passkey Passkey
}

// Verified is the event dispatched after a user logs in or confirms with a
// passkey.
type Verified[U any] struct {
	User    *U
	Passkey Passkey
}

// Deleted is the event dispatched after a user deletes a passkey.
type Deleted[U any] struct {
	User    *U
	Passkey Passkey
}
