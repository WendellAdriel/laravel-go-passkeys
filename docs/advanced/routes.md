# Customizing routes

- [Introduction](#introduction)
- [Mounting the routes yourself](#mounting-the-routes-yourself)
- [Throttling](#throttling)
- [Management middleware](#management-middleware)

## Introduction

By default, the package registers its [routes](../reference/routes.md) in your application's web group, at the paths the JavaScript client calls. The settings on this page move them, change their rate limit, and change who may manage passkeys.

## Mounting the routes yourself

To place the routes under a prefix or inside your own group, set `Routes` to `false` and call `Routes` on the package where you want them. Keep the package value, since route definitions don't receive a request:

```go
var pk = passkeys.New(func(cfg *passkeys.Config[models.User]) {
	cfg.Routes = false
})

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{pk},
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				route.Prefix("/auth").Group(pk.Routes)
			},
		},
	}
}
```

The routes keep their names, such as `passkey.login`, under any prefix. Tell the client about the new paths on each call:

```js
await Passkeys.verify({
  routes: { options: '/auth/passkeys/login/options', submit: '/auth/passkeys/login' },
})
```

## Throttling

The `Throttle` setting limits each client to six requests a minute on every route except deleting a passkey. The routes share one counter in the `passkeys` bucket. Signed-in users are counted by user, and guests by IP address.

The throttle runs before the guest check and the confirmation check. Requests those checks turn away count toward the limit, as they do in the PHP package.

You may set any middleware as the throttle, or turn it off:

```go
passkeys.New(func(cfg *passkeys.Config[models.User]) {
	cfg.Throttle = middleware.ThrottlePerMinute(10).WithLimits(rate.PerHour(60))
})
```

```go
passkeys.New(func(cfg *passkeys.Config[models.User]) {
	cfg.Throttle = nil
})
```

## Management middleware

`ManagementMiddleware` guards the three routes that add and delete passkeys: `passkey.registration-options`, `passkey.store`, and `passkey.destroy`. It is [`RequireConfirmation`](../basics/confirming-identity.md) unless you set it.

You may replace it with your own middleware, such as one that also requires a verified email address:

```go
passkeys.New(func(cfg *passkeys.Config[models.User]) {
	cfg.ManagementMiddleware = []web.Middleware{
		auth.RequireVerifiedEmail{},
		passkeys.RequireConfirmation{},
	}
})
```
