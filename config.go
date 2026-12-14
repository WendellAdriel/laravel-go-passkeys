package passkeys

import (
	"errors"
	"fmt"
	"net/url"
	"reflect"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/web"
)

// Config is the package's settings.
type Config[U any] struct {
	// RelyingPartyID is the domain that passkeys are bound to, such as
	// example.com. PASSKEYS_RELYING_PARTY_ID sets it, and it is APP_URL's host
	// unless set.
	RelyingPartyID string
	// AllowedOrigins are the origins that may complete passkey ceremonies.
	// PASSKEYS_ALLOWED_ORIGINS sets them, separated by commas, and they are
	// APP_URL unless set.
	AllowedOrigins []string
	// UserHandleSecret signs the opaque user handles that new passkeys store.
	// PASSKEYS_USER_HANDLE_SECRET sets it, and it is APP_KEY unless set.
	// Without it the application still starts, so key:generate can set
	// APP_KEY, but adding a passkey fails.
	// Existing passkeys keep the handle they were registered with, so set it
	// explicitly before you rotate APP_KEY to keep a user's handles the same.
	UserHandleSecret string
	// Timeout is how long the browser waits for the user to finish a
	// ceremony. PASSKEYS_TIMEOUT sets it, such as 90s, and it is one minute
	// unless set.
	Timeout time.Duration
	// Redirect is where a login sends the user when no page they tried to
	// visit is remembered. PASSKEYS_REDIRECT sets it, and it is / unless set.
	Redirect string

	// Routes adds the package's routes to the web group. It is true unless
	// set to false, such as to mount them yourself with [Passkeys.Routes].
	Routes bool
	// Throttle limits the requests to every route but the one that deletes a
	// passkey. It allows six requests a minute unless set, and nil turns it
	// off.
	Throttle web.Middleware
	// ManagementMiddleware guards the routes that create and delete passkeys.
	// It is [RequireConfirmation] unless set, and nil removes it.
	ManagementMiddleware []web.Middleware

	// AuthorizeLogin decides whether a user whose passkey verified may log
	// in, such as to turn away suspended accounts. Every user may log in
	// unless it is set.
	AuthorizeLogin func(r *web.Request, user *U, passkey *Passkey) bool

	// LoginResponse answers a login. By default, JSON clients get the URL to
	// go to, and browsers go to the page they tried to visit or Redirect.
	LoginResponse func(r *web.Request, user *U) *web.Response
	// ConfirmationResponse answers a confirmation. By default, JSON clients
	// get the URL to go to, and browsers go to the page they tried to visit.
	ConfirmationResponse func(r *web.Request) *web.Response
	// RegistrationResponse answers a stored passkey. By default, JSON clients
	// get the passkey's ID and name, and browsers go back with a status.
	RegistrationResponse func(r *web.Request, passkey *Passkey) *web.Response
	// DeletionResponse answers a deleted passkey. By default, JSON clients
	// get a status, and browsers go back with it.
	DeletionResponse func(r *web.Request) *web.Response
}

// configFrom reads the settings from env, falling back to the application's
// configuration.
func configFrom[U any](env *config.Env, app *config.Config) Config[U] {
	return Config[U]{
		RelyingPartyID:       env.String("PASSKEYS_RELYING_PARTY_ID", hostOf(app.App.URL)),
		AllowedOrigins:       listOr(env.List("PASSKEYS_ALLOWED_ORIGINS"), app.App.URL),
		UserHandleSecret:     env.String("PASSKEYS_USER_HANDLE_SECRET", app.App.Key),
		Timeout:              env.Value("PASSKEYS_TIMEOUT", time.Minute, parseDuration),
		Redirect:             env.String("PASSKEYS_REDIRECT", "/"),
		Routes:               true,
		Throttle:             middleware.ThrottlePerMinute(6).WithBucket("passkeys"),
		ManagementMiddleware: []web.Middleware{RequireConfirmation{}},
	}
}

// check reports the first setting that keeps passkeys from working. It
// leaves out UserHandleSecret, which only adding a passkey needs.
func (c Config[U]) check() error {
	switch {
	case c.RelyingPartyID == "":
		return errors.New("passkeys have no relying party ID: set PASSKEYS_RELYING_PARTY_ID or APP_URL")
	case len(c.AllowedOrigins) == 0:
		return errors.New("passkeys have no allowed origins: set PASSKEYS_ALLOWED_ORIGINS or APP_URL")
	case c.Timeout <= 0:
		return fmt.Errorf("the passkey timeout is %s: set PASSKEYS_TIMEOUT to a positive duration, such as 60s", c.Timeout)
	}

	return checkUserType[U]()
}

// checkUserType reports whether U has the integer ID that passkeys belong to.
func checkUserType[U any]() error {
	t := reflect.TypeFor[U]()
	if t.Kind() == reflect.Struct {
		if id, ok := t.FieldByName("ID"); ok && isInteger(id.Type.Kind()) {
			return nil
		}
	}

	return fmt.Errorf("passkeys belong to users by an integer ID: give %s an ID field of type int64", t)
}

func isInteger(kind reflect.Kind) bool {
	return kind >= reflect.Int && kind <= reflect.Uint64
}

func hostOf(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}

	return parsed.Hostname()
}

func listOr(list []string, fallback string) []string {
	if len(list) > 0 || fallback == "" {
		return list
	}

	return []string{fallback}
}

func parseDuration(value string) (time.Duration, error) {
	d, err := time.ParseDuration(value)
	if err != nil {
		return 0, errors.New("isn't a duration, such as 60s")
	}

	return d, nil
}
