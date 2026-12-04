package passkeys_test

import (
	"encoding/json"
	"net/http"
	"strconv"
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
	return client.WithSession(map[string]any{"auth.password_confirmed_at": client.Now().Unix()})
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
		AssertAuthenticatedAs(&user)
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
		AssertExactJSON(map[string]any{"redirect": "http://example.com/dashboard"})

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
	client := newApp(t, unthrottled())
	user := createUser(t, client, "taylor@example.com")
	device := newAuthenticator(t)
	_, soft := registerThroughRoutes(t, client, device, &user)

	browser := client.NewBrowser().ActingAs(&user)
	browser.GetJSON("/user/passkeys/options").
		AssertStatus(http.StatusLocked).
		AssertJSONPath("message", "Password confirmation required.")

	assertion := device.sign(optionsOf(browser.GetJSON("/passkeys/confirm/options")), soft)
	browser.PostJSON("/passkeys/confirm", map[string]any{"credential": assertion}).
		AssertOK().
		AssertExactJSON(map[string]any{"redirect": "http://example.com/"})
	browser.GetJSON("/user/passkeys/options").AssertOK()

	browser.Travel(3 * time.Hour)
	browser.GetJSON("/user/passkeys/options").AssertStatus(http.StatusLocked)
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
	acting.PostJSON("/user/passkeys", map[string]any{"name": string(make([]byte, 256)), "credential": map[string]any{"id": "x"}}).
		AssertUnprocessable().
		AssertJSONPathWhere("errors.name.0", func(message string) bool { return message != "" })
	acting.PostJSON("/user/passkeys", map[string]any{"name": "MacBook", "credential": map[string]any{"id": "x"}}).
		AssertUnprocessable().
		AssertJSONPath("errors.credential.0", "Invalid credential format.")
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
	acting.From("https://example.test/settings").WithoutRedirects().
		PostBody("/user/passkeys", "application/json", body).
		AssertRedirect("https://example.test/settings").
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
