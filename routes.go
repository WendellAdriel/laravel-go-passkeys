package passkeys

import (
	"go.laravel.com/auth"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Routes adds the routes the @laravel/passkeys client calls to route, with
// the same paths and names as Laravel's PHP passkeys package:
//
//	GET    /passkeys/login/options   passkey.login-options
//	POST   /passkeys/login           passkey.login
//	GET    /passkeys/confirm/options passkey.confirm-options
//	POST   /passkeys/confirm         passkey.confirm
//	GET    /user/passkeys/options    passkey.registration-options
//	POST   /user/passkeys            passkey.store
//	DELETE /user/passkeys/{passkey}  passkey.destroy
//
// The package adds them to the web group unless [Config.Routes] is false, so
// call Routes yourself only to place them elsewhere, such as under a prefix,
// and point the client's routes option at them:
//
//	pk := passkeys.New(func(cfg *passkeys.Config[models.User]) { cfg.Routes = false })
//
//	laravel.Options{
//		Packages: []laravel.Package{pk},
//		Routes: laravel.Routes{
//			Web: func(route *routing.Router, _ *config.Config) {
//				route.Prefix("/auth").Group(pk.Routes)
//			},
//		},
//	}
func (p *Passkeys[U]) Routes(route *routing.Router) {
	route.Middleware(p.throttled(auth.RedirectIfAuthenticated{})...).Group(func(route *routing.Router) {
		route.Get("/passkeys/login/options", p.loginOptions).Name("passkey.login-options")
		route.Post("/passkeys/login", p.login).Name("passkey.login")
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Middleware(p.throttled()...).Group(func(route *routing.Router) {
			route.Get("/passkeys/confirm/options", p.confirmationOptions).Name("passkey.confirm-options")
			route.Post("/passkeys/confirm", p.confirm).Name("passkey.confirm")
		})
		route.Middleware(p.throttled(p.config.ManagementMiddleware...)...).Group(func(route *routing.Router) {
			route.Get("/user/passkeys/options", p.registrationOptions).Name("passkey.registration-options")
			route.Post("/user/passkeys", p.store).Name("passkey.store")
		})
		route.Middleware(p.config.ManagementMiddleware...).Delete("/user/passkeys/{passkey}", p.destroy).Name("passkey.destroy")
	})
}

// throttled returns the throttle, when there is one, followed by middleware.
// The throttle comes first so it also counts the requests middleware turns
// away, as the PHP package does under the web group.
func (p *Passkeys[U]) throttled(middleware ...web.Middleware) []web.Middleware {
	if p.config.Throttle == nil {
		return middleware
	}

	return append([]web.Middleware{p.config.Throttle}, middleware...)
}
