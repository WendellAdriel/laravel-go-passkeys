# Confirming identity

- [Introduction](#introduction)
- [Confirming with a passkey](#confirming-with-a-passkey)
- [Confirming with a password](#confirming-with-a-password)
- [Browsers and the confirmation page](#browsers-and-the-confirmation-page)
- [Changing how long a confirmation lasts](#changing-how-long-a-confirmation-lasts)
- [Guarding your own routes](#guarding-your-own-routes)

## Introduction

Adding or deleting a passkey changes how someone gets into the account, so the package asks the user to prove who they are first, even when they are signed in. The `RequireConfirmation` middleware lets a user through for three hours after they confirm. Without a recent confirmation, it answers JSON requests with `423 Locked`:

```json
{ "message": "Password confirmation required." }
```

Laravel Go 0.6.0 and higher has its own password confirmation, `auth.ConfirmPassword` and `auth.RequirePassword`. The package keeps the confirmation time in the same session key, `auth.password_confirmed_at`, and in the same format, a `time.Time`. A confirmation with either one counts for both.

## Confirming with a passkey

A user who already has a passkey confirms with it. Point `verify` at the confirmation routes:

```js
const { redirect } = await Passkeys.verify({
  routes: { options: '/passkeys/confirm/options', submit: '/passkeys/confirm' },
})
```

The device offers only the signed-in user's passkeys, and a passkey of anyone else fails. The response sends the user back to the page they tried to visit, or to `/`.

## Confirming with a password

A user without a passkey confirms with their password. On Laravel Go 0.6.0 and higher, `auth.ConfirmPassword` checks it and records the confirmation. On earlier versions, check it in your own handler and call `MarkConfirmed`:

```go
type ConfirmPasswordForm struct {
	Password string `json:"password"`
}

func (f *ConfirmPasswordForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required))
}

func ConfirmPassword(r *web.Request) *web.Response {
	form, err := r.Validate[ConfirmPasswordForm]()
	if err != nil {
		return web.Fail(err)
	}
	if !auth.CheckPassword(r, form.Password) {
		return web.Invalid("password", "The provided password is incorrect.")
	}

	passkeys.MarkConfirmed(r)

	return auth.RedirectIntended("/")
}
```

## Browsers and the confirmation page

A request that doesn't ask for JSON goes to the route named `password.confirm`, when your application has one. The package remembers where the user was going, the page of a `GET` request or the page a form came from, so `auth.RedirectIntended` brings them back after they confirm:

```go
route.Get("/confirm-password", confirmation.Show).Name("password.confirm")
route.Post("/confirm-password", confirmation.ConfirmPassword)
```

Without that route, browsers get the `423` response too.

## Changing how long a confirmation lasts

`RequireConfirmation` has a `Timeout` field. Set your own instance as the management middleware:

```go
passkeys.New(func(cfg *passkeys.Config[models.User]) {
	cfg.ManagementMiddleware = []web.Middleware{passkeys.RequireConfirmation{Timeout: 15 * time.Minute}}
})
```

To let signed-in users manage passkeys without confirming, set `ManagementMiddleware` to `nil`.

## Guarding your own routes

`RequireConfirmation` is ordinary middleware, so you may put it in front of other sensitive routes, such as changing an email address or deleting the account:

```go
route.Middleware(auth.Authenticate{}, passkeys.RequireConfirmation{}).Group(func(route *routing.Router) {
	route.Delete("/account", account.Destroy)
})
```
