package passkeys

import (
	"errors"
	"fmt"
	"net/url"
	"reflect"
	"time"

	"go.laravel.com/config"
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
	// UserHandleSecret signs the opaque user handles that authenticators
	// store. PASSKEYS_USER_HANDLE_SECRET sets it, and it is APP_KEY unless set.
	// Set it explicitly before you rotate APP_KEY, or existing passkeys stop
	// matching their users.
	UserHandleSecret string
	// Timeout is how long the browser waits for the user to finish a
	// ceremony. PASSKEYS_TIMEOUT sets it, such as 90s, and it is one minute
	// unless set.
	Timeout time.Duration
}

// configFrom reads the settings from env, falling back to the application's
// configuration.
func configFrom[U any](env *config.Env, app *config.Config) Config[U] {
	return Config[U]{
		RelyingPartyID:   env.String("PASSKEYS_RELYING_PARTY_ID", hostOf(app.App.URL)),
		AllowedOrigins:   listOr(env.List("PASSKEYS_ALLOWED_ORIGINS"), app.App.URL),
		UserHandleSecret: env.String("PASSKEYS_USER_HANDLE_SECRET", app.App.Key),
		Timeout:          env.Value("PASSKEYS_TIMEOUT", time.Minute, parseDuration),
	}
}

// check reports the first setting that keeps passkeys from working.
func (c Config[U]) check() error {
	switch {
	case c.RelyingPartyID == "":
		return errors.New("passkeys have no relying party ID: set PASSKEYS_RELYING_PARTY_ID or APP_URL")
	case len(c.AllowedOrigins) == 0:
		return errors.New("passkeys have no allowed origins: set PASSKEYS_ALLOWED_ORIGINS or APP_URL")
	case c.UserHandleSecret == "":
		return errors.New("passkeys have no user handle secret: set PASSKEYS_USER_HANDLE_SECRET or APP_KEY")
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
