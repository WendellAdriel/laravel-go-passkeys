package passkeys

import (
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/urls"
	"go.laravel.com/web"
)

const (
	// confirmedKey is the session key of when the user last confirmed who
	// they are, the same key as Laravel's password confirmation.
	confirmedKey = "auth.password_confirmed_at"
	// intendedKey is the session key of the page the user tried to visit,
	// the same key package auth uses.
	intendedKey = "url.intended"
)

// RequireConfirmation is a middleware that lets a user through only when they
// confirmed who they are recently, with a passkey or by any means that calls
// [MarkConfirmed]. It guards the routes that create and delete passkeys
// unless [Config.ManagementMiddleware] says otherwise.
//
// Others fail with 423 Locked, which the @laravel/passkeys client reports so
// the page can ask for a confirmation. Browsers go to the route named
// "password.confirm" instead, when the application has one, and come back
// after confirming.
type RequireConfirmation struct {
	// Timeout is how long a confirmation lasts. It is three hours unless set,
	// as in Laravel.
	Timeout time.Duration
}

// Handle calls next for a user who confirmed recently.
func (m RequireConfirmation) Handle(r *web.Request, next web.Next) *web.Response {
	timeout := m.Timeout
	if timeout <= 0 {
		timeout = 3 * time.Hour
	}
	if confirmedAt, ok := r.Session().Value[int64](confirmedKey); ok && date.Now(r).Unix()-confirmedAt <= int64(timeout/time.Second) {
		return next(r)
	}

	if r.ExpectsJSON() || !urls.Has(r, "password.confirm") {
		return web.Fail(&web.Error{Status: http.StatusLocked, Message: "Password confirmation required."})
	}
	r.Session().Put(intendedKey, returnURL(r))

	return web.RedirectRoute("password.confirm")
}

// returnURL is where the user comes back to after confirming: the page a GET
// request asked for, or the page another request came from, as in Laravel.
func returnURL(r *web.Request) string {
	if r.Method == http.MethodGet {
		return r.FullURL()
	}
	if referer := r.Header.Get("Referer"); referer != "" {
		return referer
	}
	if previous := r.Session().PreviousURL(); previous != "" {
		return previous
	}

	return urls.To(r, "/")
}

// MarkConfirmed records that the user confirmed who they are now, such as
// after checking their password, so [RequireConfirmation] lets them through.
// A passkey confirmation calls it already.
func MarkConfirmed(r *web.Request) {
	r.Session().Put(confirmedKey, date.Now(r).Unix())
}

// intended takes the page the user tried to visit from the session, or
// returns fallback, as an absolute URL.
func intended(r *web.Request, fallback string) string {
	if page, ok := r.Session().Pull[string](intendedKey); ok && page != "" {
		return page
	}

	return urls.To(r, fallback)
}
