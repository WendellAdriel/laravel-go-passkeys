package passkeys_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
	"go.laravel.com/webtest"

	passkeys "github.com/WendellAdriel/laravel-go-passkeys"
)

// unthrottled turns the throttle off, so a test makes as many requests as it
// needs, and applies configure.
func unthrottled(configure ...func(cfg *passkeys.Config[User])) laraveltest.Option {
	return configured(append([]func(cfg *passkeys.Config[User]){func(cfg *passkeys.Config[User]) { cfg.Throttle = nil }}, configure...)...)
}

// confirmed starts client's session as one whose user confirmed who they are.
func confirmed(client *laraveltest.Client) *laraveltest.Client {
	return client.WithSession(map[string]any{"auth.password_confirmed_at": client.Now().UTC()})
}

// optionsOf reads the ceremony options of a response from the package's routes.
func optionsOf(res *webtest.Response) json.RawMessage {
	return res.AssertOK().JSON[struct {
		Options json.RawMessage `json:"options"`
	}]().Options
}

// registerThroughRoutes registers a passkey for user through the package's
// routes and returns its ID.
func registerThroughRoutes(t testing.TB, client *laraveltest.Client, device *authenticator, user *User) (int64, *softPasskey) {
	t.Helper()

	acting := confirmed(client).ActingAs(user)
	credential, soft := device.create(optionsOf(acting.GetJSON("/user/passkeys/options")))
	res := acting.PostJSON("/user/passkeys", map[string]any{"name": "MacBook", "credential": credential}).
		AssertOK().
		AssertJSONPath("status", "passkey-registered").
		AssertJSONPath("name", "MacBook")
	id, err := strconv.ParseInt(res.JSON[struct {
		ID string `json:"id"`
	}]().ID, 10, 64)
	if err != nil {
		t.Fatalf("the passkey's ID isn't an integer in a string: %v", err)
	}

	return id, soft
}

func TestAPasskeyRegisteredThroughTheRoutesLogsItsUserIn(t *testing.T) {
	client := newApp(t, unthrottled())
	user := createUser(t, client, "taylor@example.com")
	device := newAuthenticator(t)
	id, soft := registerThroughRoutes(t, client, device, &user)

	guest := client.NewBrowser()
	assertion := device.sign(optionsOf(guest.GetJSON("/passkeys/login/options")), soft)
	guest.PostJSON("/passkeys/login", map[string]any{"credential": assertion, "remember": true}).
		AssertOK().
		AssertExactJSON(map[string]any{"redirect": "http://example.com/"}).
		AssertAuthenticatedAs(&user).
		AssertCookiePresent("remember_web")
	client.AssertDatabaseHas("passkeys", map[string]any{"id": id, "user_id": user.ID})
	guest.WithoutRedirects().GetJSON("/passkeys/login/options").AssertRedirect("http://example.com/")
}

func TestALoginGoesToThePageTheUserTriedToVisit(t *testing.T) {
	client := newApp(t, unthrottled(func(cfg *passkeys.Config[User]) { cfg.Redirect = "/dashboard" }))
	user := createUser(t, client, "taylor@example.com")
	device := newAuthenticator(t)
	_, soft := registerThroughRoutes(t, client, device, &user)

	guest := client.NewBrowser()
	assertion := device.sign(optionsOf(guest.GetJSON("/passkeys/login/options")), soft)
	guest.PostJSON("/passkeys/login", map[string]any{"credential": assertion}).
		AssertExactJSON(map[string]any{"redirect": "http://example.com/dashboard"}).
		AssertCookieMissing("remember_web")

	other := client.NewBrowser().WithSession(map[string]any{"url.intended": "https://example.test/billing"})
	assertion = device.sign(optionsOf(other.GetJSON("/passkeys/login/options")), soft)
	other.PostJSON("/passkeys/login", map[string]any{"credential": assertion}).
		AssertExactJSON(map[string]any{"redirect": "https://example.test/billing"})
}

func TestALoginThatAuthorizeLoginRefusesLeavesTheUserAGuest(t *testing.T) {
	client := newApp(t, unthrottled(func(cfg *passkeys.Config[User]) {
		cfg.AuthorizeLogin = func(_ *web.Request, user *User, _ *passkeys.Passkey) bool { return user.Email != "banned@example.com" }
	}))
	user := createUser(t, client, "banned@example.com")
	device := newAuthenticator(t)
	_, soft := registerThroughRoutes(t, client, device, &user)

	guest := client.NewBrowser()
	assertion := device.sign(optionsOf(guest.GetJSON("/passkeys/login/options")), soft)
	guest.PostJSON("/passkeys/login", map[string]any{"credential": assertion}).
		AssertUnprocessable().
		AssertJSONPath("errors.credential.0", "Unable to sign in with this account.").
		AssertGuest()
}

func TestManagingPasskeysNeedsARecentConfirmation(t *testing.T) {
	// The session outlives the confirmation, so only the confirmation expires.
	client := newApp(t, unthrottled(), laraveltest.Env(map[string]string{"SESSION_LIFETIME": "600"}))
	user := createUser(t, client, "taylor@example.com")
	device := newAuthenticator(t)
	_, soft := registerThroughRoutes(t, client, device, &user)

	browser := client.NewBrowser().ActingAs(&user)
	browser.FreezeSecond()
	browser.GetJSON("/user/passkeys/options").
		AssertStatus(http.StatusLocked).
		AssertJSONPath("message", "Password confirmation required.")

	assertion := device.sign(optionsOf(browser.GetJSON("/passkeys/confirm/options")), soft)
	browser.PostJSON("/passkeys/confirm", map[string]any{"credential": assertion}).
		AssertOK().
		AssertExactJSON(map[string]any{"redirect": "http://example.com/"})
	browser.GetJSON("/user/passkeys/options").AssertOK()

	browser.Travel(3 * time.Hour)
	browser.GetJSON("/user/passkeys/options").AssertOK()
	browser.Travel(time.Second)
	browser.GetJSON("/user/passkeys/options").AssertStatus(http.StatusLocked)
}

// auth.ConfirmPassword and auth.RequirePassword need a newer Laravel Go than the
// package does, so these tests check the time.Time that both keep in the session.
func TestAConfirmationFromAuthConfirmPasswordLetsTheUserManagePasskeys(t *testing.T) {
	client := newApp(t, unthrottled())
	user := createUser(t, client, "taylor@example.com")

	client.WithSession(map[string]any{"auth.password_confirmed_at": client.Now().UTC()}).ActingAs(&user).
		GetJSON("/user/passkeys/options").
		AssertOK()
}

func TestMarkConfirmedStoresTheTimeThatAuthRequirePasswordReads(t *testing.T) {
	confirm := laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Routes.Web = func(route *routing.Router, _ *config.Config) {
			route.Post("/confirm-password", func(r *web.Request) *web.Response {
				passkeys.MarkConfirmed(r)

				return web.NoContent()
			})
		}
	})
	client := newApp(t, confirm)
	client.FreezeSecond()

	client.PostJSON("/confirm-password", nil).
		AssertNoContent().
		AssertSessionWhere("auth.password_confirmed_at", func(at time.Time) bool { return at.Equal(client.Now()) })
}

func TestABrowserThatMustConfirmGoesToTheConfirmationPage(t *testing.T) {
	confirmPage := laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Routes.Web = func(route *routing.Router, _ *config.Config) {
			route.Get("/confirm-password", func(*web.Request) *web.Response { return web.Text("confirm") }).Name("password.confirm")
		}
	})
	client := newApp(t, unthrottled(), confirmPage)
	user := createUser(t, client, "taylor@example.com")

	client.ActingAs(&user).WithoutRedirects().Get("/user/passkeys/options").
		AssertRedirect("http://example.com/confirm-password").
		AssertSessionHas("url.intended", "http://example.com/user/passkeys/options")
	client.ActingAs(&user).From("http://example.com/settings").WithoutRedirects().Delete("/user/passkeys/1").
		AssertRedirect("http://example.com/confirm-password").
		AssertSessionHas("url.intended", "http://example.com/settings")
}

func TestConfirmingWithAnotherUsersPasskeyFails(t *testing.T) {
	client := newApp(t, unthrottled())
	owner := createUser(t, client, "taylor@example.com")
	other := createUser(t, client, "abigail@example.com")
	device := newAuthenticator(t)
	_, soft := registerThroughRoutes(t, client, device, &owner)

	browser := client.NewBrowser().ActingAs(&other)
	assertion := device.sign(optionsOf(browser.GetJSON("/passkeys/confirm/options")), soft)
	browser.PostJSON("/passkeys/confirm", map[string]any{"credential": assertion}).
		AssertUnprocessable().
		AssertSessionMissing("auth.password_confirmed_at")
}

func TestGuestsCantReachTheUsersRoutes(t *testing.T) {
	client := newApp(t, unthrottled())

	client.GetJSON("/passkeys/confirm/options").AssertUnauthorized()
	client.GetJSON("/user/passkeys/options").AssertUnauthorized()
	client.DeleteJSON("/user/passkeys/1").AssertUnauthorized()
}

func TestStoringAPasskeyValidatesItsInput(t *testing.T) {
	client := newApp(t, unthrottled())
	user := createUser(t, client, "taylor@example.com")
	acting := confirmed(client).ActingAs(&user)

	acting.PostJSON("/user/passkeys", map[string]any{}).
		AssertUnprocessable().
		AssertJSONPath("errors.name.0", "The name field is required.").
		AssertJSONPath("errors.credential.0", "The credential field is required.")
	errors := acting.PostJSON("/user/passkeys", map[string]any{"name": strings.Repeat("a", 256), "credential": map[string]any{"id": "x", "type": "secret-key"}}).
		AssertUnprocessable().
		JSON[struct {
		Errors map[string][]string `json:"errors"`
	}]().Errors
	want := map[string][]string{
		"name":                {"The name field must not be greater than 255 characters."},
		"credential.rawId":    {"The credential.raw id field is required."},
		"credential.type":     {"The selected credential.type is invalid."},
		"credential.response": {"The credential.response field is required."},
	}
	if !reflect.DeepEqual(errors, want) {
		t.Errorf("errors %v, want %v", errors, want)
	}
	acting.PostJSON("/user/passkeys", map[string]any{"name": "MacBook", "credential": map[string]any{"id": "x", "rawId": "x", "type": "public-key", "response": map[string]any{"clientDataJSON": "x"}}}).
		AssertUnprocessable().
		AssertJSONPath("errors.credential.0", "Unable to register passkey. Please try again.")
}

func TestABrowserLoginGoesToTheRedirect(t *testing.T) {
	client := newApp(t, unthrottled(func(cfg *passkeys.Config[User]) { cfg.Redirect = "/dashboard" }))
	user := createUser(t, client, "taylor@example.com")
	device := newAuthenticator(t)
	_, soft := registerThroughRoutes(t, client, device, &user)

	guest := client.NewBrowser()
	body, err := json.Marshal(map[string]any{"credential": device.sign(optionsOf(guest.GetJSON("/passkeys/login/options")), soft)})
	if err != nil {
		t.Fatal(err)
	}
	guest.WithoutRedirects().PostBody("/passkeys/login", "application/json", body).
		AssertRedirect("http://example.com/dashboard").
		AssertAuthenticatedAs(&user)
}

func TestABrowserThatStoresAPasskeyGoesBackWithAStatus(t *testing.T) {
	client := newApp(t, unthrottled())
	user := createUser(t, client, "taylor@example.com")
	device := newAuthenticator(t)
	acting := confirmed(client).ActingAs(&user)

	credential, _ := device.create(optionsOf(acting.GetJSON("/user/passkeys/options")))
	body, err := json.Marshal(map[string]any{"name": "MacBook", "credential": credential})
	if err != nil {
		t.Fatal(err)
	}
	acting.From("http://example.com/settings").WithoutRedirects().
		PostBody("/user/passkeys", "application/json", body).
		AssertRedirect("http://example.com/settings").
		AssertSessionHas("status", "passkey-registered")
}

func TestAUserDeletesOnlyTheirOwnPasskeys(t *testing.T) {
	client := newApp(t, unthrottled())
	owner := createUser(t, client, "taylor@example.com")
	other := createUser(t, client, "abigail@example.com")
	id, _ := registerThroughRoutes(t, client, newAuthenticator(t), &owner)
	path := "/user/passkeys/" + strconv.FormatInt(id, 10)

	confirmed(client.NewBrowser()).ActingAs(&other).DeleteJSON(path).AssertForbidden()
	confirmed(client.NewBrowser()).ActingAs(&owner).DeleteJSON("/user/passkeys/999").AssertNotFound()
	client.NewBrowser().ActingAs(&owner).DeleteJSON(path).AssertStatus(http.StatusLocked)
	client.AssertDatabaseHas("passkeys", map[string]any{"id": id})

	confirmed(client.NewBrowser()).ActingAs(&owner).DeleteJSON(path).
		AssertOK().
		AssertExactJSON(map[string]any{"status": "passkey-deleted"})
	client.AssertDatabaseMissing("passkeys", map[string]any{"id": id})
}

func TestTheRoutesAllowSixRequestsAMinute(t *testing.T) {
	client := newApp(t)

	for range 6 {
		client.GetJSON("/passkeys/login/options").AssertOK()
	}
	client.GetJSON("/passkeys/login/options").AssertTooManyRequests()
}

func TestTheThrottleCountsRequestsThatNeedAConfirmation(t *testing.T) {
	client := newApp(t)
	user := createUser(t, client, "taylor@example.com")
	acting := client.ActingAs(&user)

	for range 6 {
		acting.GetJSON("/user/passkeys/options").AssertStatus(http.StatusLocked)
	}
	acting.GetJSON("/user/passkeys/options").AssertTooManyRequests()
}

func TestTheThrottleCountsSignedInUsersOnTheLoginRoutes(t *testing.T) {
	client := newApp(t)
	user := createUser(t, client, "taylor@example.com")
	acting := client.ActingAs(&user).WithoutRedirects()

	for range 6 {
		acting.GetJSON("/passkeys/login/options").AssertFound()
	}
	acting.GetJSON("/passkeys/login/options").AssertTooManyRequests()
}

func TestDeletingPasskeysIsntThrottled(t *testing.T) {
	client := newApp(t)
	user := createUser(t, client, "taylor@example.com")
	acting := confirmed(client).ActingAs(&user)

	for range 7 {
		acting.DeleteJSON("/user/passkeys/999").AssertNotFound()
	}
}

func TestTheRoutesCanBeMountedElsewhere(t *testing.T) {
	pk := passkeys.New(func(cfg *passkeys.Config[User]) { cfg.Routes = false })
	prefixed := laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Packages = []laravel.Package{pk}
		options.Routes.Web = func(route *routing.Router, _ *config.Config) {
			route.Prefix("/auth").Group(pk.Routes)
		}
	})
	client := newApp(t, prefixed)

	client.GetJSON("/passkeys/login/options").AssertNotFound()
	client.GetJSON("/auth/passkeys/login/options").AssertOK()
}

func TestResponsesCanBeReplaced(t *testing.T) {
	client := newApp(t, unthrottled(func(cfg *passkeys.Config[User]) {
		cfg.ManagementMiddleware = nil
		cfg.RegistrationResponse = func(_ *web.Request, passkey *passkeys.Passkey) *web.Response {
			return web.JSON(map[string]any{"created": passkey.Name})
		}
		cfg.DeletionResponse = func(*web.Request) *web.Response { return web.NoContent() }
	}))
	user := createUser(t, client, "taylor@example.com")
	acting := client.ActingAs(&user)

	credential, _ := newAuthenticator(t).create(optionsOf(acting.GetJSON("/user/passkeys/options")))
	acting.PostJSON("/user/passkeys", map[string]any{"name": "MacBook", "credential": credential}).
		AssertExactJSON(map[string]any{"created": "MacBook"})
	passkeys, err := passkeys.From[User](client.Context()).List(client.Context(), &user)
	if err != nil || len(passkeys) != 1 {
		t.Fatalf("passkeys %v, err %v", passkeys, err)
	}
	acting.DeleteJSON("/user/passkeys/" + strconv.FormatInt(passkeys[0].ID, 10)).AssertNoContent()
}

func TestPasskeysCantBeAddedWithoutAUserHandleSecret(t *testing.T) {
	client := newApp(t, unthrottled(func(cfg *passkeys.Config[User]) { cfg.UserHandleSecret = "" }))
	user := createUser(t, client, "taylor@example.com")

	res := confirmed(client).ActingAs(&user).GetJSON("/user/passkeys/options").AssertServerError()
	if res.Cause == nil || !strings.Contains(res.Cause.Error(), "PASSKEYS_USER_HANDLE_SECRET") {
		t.Errorf("the response was rendered from %v, want an error naming PASSKEYS_USER_HANDLE_SECRET", res.Cause)
	}
}
