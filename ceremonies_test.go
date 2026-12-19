package passkeys_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/eventtest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	passkeys "github.com/WendellAdriel/laravel-go-passkeys"
)

// ceremonyRoutes runs the package's service API from test routes.
var ceremonyRoutes = laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
	options.Routes.Web = func(route *routing.Router, _ *config.Config) {
		route.Get("/register-options", func(r *web.Request) *web.Response {
			options, err := passkeys.From[User](r).RegistrationOptions(r, r.User[User]())
			if err != nil {
				return web.Fail(err)
			}

			return web.JSON(options)
		})
		route.Post("/register", func(r *web.Request) *web.Response {
			body, err := r.Bind[struct {
				Name       string         `json:"name"`
				Credential map[string]any `json:"credential"`
			}]()
			if err != nil {
				return web.Fail(err)
			}
			passkey, err := passkeys.From[User](r).Store(r, r.User[User](), body.Name, raw(body.Credential))
			if err != nil {
				return web.Fail(err)
			}

			return web.JSON(passkey)
		})
		route.Get("/verify-options", func(r *web.Request) *web.Response {
			options, err := passkeys.From[User](r).VerificationOptions(r, r.User[User]())
			if err != nil {
				return web.Fail(err)
			}

			return web.JSON(options)
		})
		route.Post("/verify", func(r *web.Request) *web.Response {
			body, err := r.Bind[struct {
				Credential map[string]any `json:"credential"`
			}]()
			if err != nil {
				return web.Fail(err)
			}
			user, passkey, err := passkeys.From[User](r).Verify(r, r.User[User](), raw(body.Credential))
			if err != nil {
				return web.Fail(err)
			}

			return web.JSON(map[string]any{"user": user.ID, "passkey": passkey.ID, "counter": passkey.Credential.V.Counter})
		})
	}
})

func raw(value map[string]any) json.RawMessage {
	data, _ := json.Marshal(value)

	return data
}

func createUser(t testing.TB, client *laraveltest.Client, email string) User {
	t.Helper()

	user := User{Name: "Taylor", Email: email, Password: "secret"}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	return user
}

// register registers a passkey for user through the routes.
func register(t testing.TB, client *laraveltest.Client, device *authenticator, user *User) (passkeys.Passkey, *softPasskey) {
	t.Helper()

	options := client.ActingAs(user).Get("/register-options").AssertOK().JSON[json.RawMessage]()
	credential, soft := device.create(options)
	passkey := client.ActingAs(user).PostJSON("/register", map[string]any{"name": "MacBook", "credential": credential}).AssertOK().JSON[passkeys.Passkey]()

	return passkey, soft
}

func TestRegistrationOptionsDescribeTheUserAndExcludeTheirPasskeys(t *testing.T) {
	client := newApp(t, ceremonyRoutes)
	user := createUser(t, client, "taylor@example.com")
	register(t, client, newAuthenticator(t), &user)

	var options struct {
		RP   struct{ ID, Name string }
		User struct {
			ID          string `json:"id"`
			Name        string `json:"name"`
			DisplayName string `json:"displayName"`
		}
		PubKeyCredParams []struct {
			Alg int `json:"alg"`
		}
		AuthenticatorSelection struct {
			ResidentKey      string `json:"residentKey"`
			UserVerification string `json:"userVerification"`
		}
		Attestation        string
		Timeout            int
		ExcludeCredentials []struct{ ID string }
	}
	raw := client.ActingAs(&user).Get("/register-options").JSON[json.RawMessage]()
	if err := json.Unmarshal(raw, &options); err != nil {
		t.Fatal(err)
	}

	if options.RP.ID != "example.test" || options.User.Name != "taylor@example.com" || options.User.DisplayName != "Taylor" {
		t.Errorf("rp %+v, user %+v", options.RP, options.User)
	}
	mac := hmac.New(sha256.New, []byte(passkeys.From[User](client.Context()).Config().UserHandleSecret))
	mac.Write([]byte("users|" + user.AuthIdentifier()))
	if handle, want := string(decoded(t, options.User.ID)), hex.EncodeToString(mac.Sum(nil)); handle != want {
		t.Errorf("the user handle is %q, want %q, the PHP package's HMAC of the table and ID", handle, want)
	}
	if len(options.PubKeyCredParams) != 2 || options.PubKeyCredParams[0].Alg != -7 || options.PubKeyCredParams[1].Alg != -257 {
		t.Errorf("algorithms %+v, want ES256 then RS256", options.PubKeyCredParams)
	}
	if options.AuthenticatorSelection.ResidentKey != "required" || options.AuthenticatorSelection.UserVerification != "required" {
		t.Errorf("authenticator selection %+v", options.AuthenticatorSelection)
	}
	if options.Attestation != "none" || options.Timeout != 60000 {
		t.Errorf("attestation %q, timeout %d", options.Attestation, options.Timeout)
	}
	if len(options.ExcludeCredentials) != 1 {
		t.Errorf("excluded %d credentials, want the user's 1", len(options.ExcludeCredentials))
	}
}

func TestRegisteringAPasskeyStoresItForTheUser(t *testing.T) {
	client := newApp(t, ceremonyRoutes)
	events := eventtest.New(client, eventtest.Only(passkeys.Registered[User]{}))
	user := createUser(t, client, "taylor@example.com")

	passkey, soft := register(t, client, newAuthenticator(t), &user)

	stored, err := model.Find[passkeys.Passkey](client.Context(), passkey.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.UserID != user.AuthIdentifier() || stored.Name != "MacBook" || stored.CredentialID != encoded(soft.id) {
		t.Errorf("stored %+v", stored)
	}
	if stored.Authenticator() != "Apple Passwords" || string(stored.Credential.V.UserHandle) != string(soft.userHandle) {
		t.Errorf("credential %+v", stored.Credential.V)
	}
	events.AssertDispatched(func(e passkeys.Registered[User]) bool { return e.User.ID == user.ID && e.Passkey.ID == passkey.ID })
}

func TestRegistrationRefusesCredentialsThatDontAnswerItsOptions(t *testing.T) {
	tests := map[string]func(t *testing.T, client *laraveltest.Client, user *User) json.RawMessage{
		"another origin": func(t *testing.T, client *laraveltest.Client, user *User) json.RawMessage {
			device := newAuthenticator(t)
			device.origin = "https://evil.test"
			credential, _ := device.create(client.ActingAs(user).Get("/register-options").JSON[json.RawMessage]())

			return credential
		},
		"another challenge": func(t *testing.T, client *laraveltest.Client, user *User) json.RawMessage {
			stale := client.ActingAs(user).Get("/register-options").JSON[json.RawMessage]()
			client.ActingAs(user).Get("/register-options")
			credential, _ := newAuthenticator(t).create(stale)

			return credential
		},
	}
	for name, credential := range tests {
		t.Run(name, func(t *testing.T) {
			client := newApp(t, ceremonyRoutes)
			user := createUser(t, client, "taylor@example.com")

			client.ActingAs(&user).PostJSON("/register", map[string]any{"name": "Key", "credential": credential(t, client, &user)}).
				AssertUnprocessable().
				AssertInvalidMessage("credential", "Unable to register passkey. Please try again.")
			client.AssertDatabaseEmpty("passkeys")
		})
	}
}

func TestRegistrationOptionsServeOneAttempt(t *testing.T) {
	client := newApp(t, ceremonyRoutes)
	user := createUser(t, client, "taylor@example.com")
	credential, _ := newAuthenticator(t).create(client.ActingAs(&user).Get("/register-options").JSON[json.RawMessage]())

	client.ActingAs(&user).PostJSON("/register", map[string]any{"name": "Key", "credential": credential}).AssertOK()
	client.ActingAs(&user).PostJSON("/register", map[string]any{"name": "Key", "credential": credential}).
		AssertInvalidMessage("credential", "Passkey registration session expired. Please try again.")
}

func TestAPasskeyRegistersOnce(t *testing.T) {
	client := newApp(t, ceremonyRoutes)
	taylor := createUser(t, client, "taylor@example.com")
	device := newAuthenticator(t)
	_, soft := register(t, client, device, &taylor)

	// The authenticator answers new options with a credential ID it already registered.
	duplicate := recreate(t, device, client.ActingAs(&taylor).Get("/register-options").JSON[json.RawMessage](), soft)

	client.ActingAs(&taylor).PostJSON("/register", map[string]any{"name": "Again", "credential": duplicate}).
		AssertInvalidMessage("credential", "Unable to register this passkey.")
	client.AssertDatabaseCount("passkeys", 1)
}

func TestAPasskeyAConcurrentRequestStoredIsRefused(t *testing.T) {
	client := newApp(t, ceremonyRoutes)
	taylor := createUser(t, client, "taylor@example.com")
	credential, _ := newAuthenticator(t).create(client.ActingAs(&taylor).Get("/register-options").JSON[json.RawMessage]())

	// Another request stores the same passkey after Store checks for it and
	// before Store inserts it. The trigger's row rolls back with the refused
	// insert, so the table count shows nothing here.
	_, err := db.Exec(client.Context(), `create trigger concurrent_registration before insert on passkeys
		when new.name = 'Key'
		begin
			insert into passkeys (user_id, name, credential_id, credential) values (new.user_id, 'Concurrent', new.credential_id, new.credential);
		end`)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&taylor).PostJSON("/register", map[string]any{"name": "Key", "credential": credential}).
		AssertInvalidMessage("credential", "Unable to register this passkey.")
}

// recreate answers options with a new key under soft's credential ID.
func recreate(t *testing.T, device *authenticator, options json.RawMessage, soft *softPasskey) json.RawMessage {
	t.Helper()

	device.passkeys = map[string]*softPasskey{}
	random := randomID
	randomID = func() []byte { return soft.id }
	defer func() { randomID = random }()
	credential, _ := device.create(options)

	return credential
}

func TestALoginVerifiesAnyUsersPasskey(t *testing.T) {
	client := newApp(t, ceremonyRoutes)
	events := eventtest.New(client, eventtest.Only(passkeys.Verified[User]{}))
	user := createUser(t, client, "taylor@example.com")
	device := newAuthenticator(t)
	passkey, soft := register(t, client, device, &user)

	browser := client.NewBrowser()
	options := browser.Get("/verify-options").AssertOK().JSON[json.RawMessage]()
	var request struct {
		RPID             string `json:"rpId"`
		UserVerification string `json:"userVerification"`
		AllowCredentials []any  `json:"allowCredentials"`
	}
	_ = json.Unmarshal(options, &request)
	if request.RPID != "example.test" || request.UserVerification != "required" || len(request.AllowCredentials) != 0 {
		t.Errorf("login options %s", options)
	}

	verified := browser.PostJSON("/verify", map[string]any{"credential": device.sign(options, soft)}).AssertOK().JSON[map[string]float64]()
	if int64(verified["user"]) != user.ID || int64(verified["passkey"]) != passkey.ID || verified["counter"] != 1 {
		t.Errorf("verified %v", verified)
	}
	stored, _ := model.Find[passkeys.Passkey](client.Context(), passkey.ID)
	if stored.LastUsedAt == nil || stored.Credential.V.Counter != 1 {
		t.Errorf("stored %+v", stored)
	}
	events.AssertDispatched(func(e passkeys.Verified[User]) bool { return e.User.ID == user.ID })
}

func TestAConfirmationOffersAndAcceptsOnlyTheUsersPasskeys(t *testing.T) {
	client := newApp(t, ceremonyRoutes)
	taylor := createUser(t, client, "taylor@example.com")
	abigail := createUser(t, client, "abigail@example.com")
	device := newAuthenticator(t)
	register(t, client, device, &taylor)
	_, abigails := register(t, client, device, &abigail)

	options := client.ActingAs(&taylor).Get("/verify-options").JSON[json.RawMessage]()
	var request struct {
		AllowCredentials []struct{ ID string } `json:"allowCredentials"`
	}
	_ = json.Unmarshal(options, &request)
	if len(request.AllowCredentials) != 1 {
		t.Errorf("allowed %d credentials, want Taylor's 1", len(request.AllowCredentials))
	}

	client.ActingAs(&taylor).PostJSON("/verify", map[string]any{"credential": device.sign(options, abigails)}).
		AssertInvalidMessage("credential", "Passkey not recognized. It may have been removed from your account.")
}

func TestVerificationRefusesPasskeysItCantTrust(t *testing.T) {
	tests := map[string]struct {
		change func(device *authenticator, soft *softPasskey)
		want   string
	}{
		"an unknown passkey": {
			change: func(_ *authenticator, soft *softPasskey) { soft.id = randomID() },
			want:   "Passkey not recognized. It may have been removed from your account.",
		},
		"another key's signature": {
			change: func(_ *authenticator, soft *softPasskey) { soft.key = newKey() },
			want:   "Unable to verify passkey. Please try again.",
		},
		"another origin": {
			change: func(device *authenticator, _ *softPasskey) { device.origin = "https://evil.test" },
			want:   "Unable to verify passkey. Please try again.",
		},
		"a corrupted user handle": {
			change: func(_ *authenticator, soft *softPasskey) { soft.userHandle = []byte("corrupted") },
			want:   "This passkey can no longer be used. Please remove it from your account and register a new one.",
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			client := newApp(t, ceremonyRoutes)
			user := createUser(t, client, "taylor@example.com")
			device := newAuthenticator(t)
			_, soft := register(t, client, device, &user)
			test.change(device, soft)

			browser := client.NewBrowser()
			options := browser.Get("/verify-options").JSON[json.RawMessage]()
			browser.PostJSON("/verify", map[string]any{"credential": device.sign(options, soft)}).
				AssertStatus(http.StatusUnprocessableEntity).
				AssertInvalidMessage("credential", test.want)
		})
	}
}

func TestASignatureCounterThatGoesBackRefusesTheLogin(t *testing.T) {
	client := newApp(t, ceremonyRoutes)
	user := createUser(t, client, "taylor@example.com")
	device := newAuthenticator(t)
	_, soft := register(t, client, device, &user)
	browser := client.NewBrowser()

	soft.counter = 5
	browser.PostJSON("/verify", map[string]any{"credential": device.sign(browser.Get("/verify-options").JSON[json.RawMessage](), soft)}).AssertOK()

	// A clone of the passkey still counts from where it was copied.
	soft.counter = 1
	browser.PostJSON("/verify", map[string]any{"credential": device.sign(browser.Get("/verify-options").JSON[json.RawMessage](), soft)}).
		AssertInvalidMessage("credential", "Unable to verify passkey. Please try again.")
}

func TestACredentialFromTheOtherCeremonyFailsLikeABadOne(t *testing.T) {
	client := newApp(t, ceremonyRoutes)
	user := createUser(t, client, "taylor@example.com")
	device := newAuthenticator(t)
	created, soft := device.create(client.ActingAs(&user).Get("/register-options").JSON[json.RawMessage]())
	client.ActingAs(&user).Get("/verify-options")

	client.ActingAs(&user).PostJSON("/verify", map[string]any{"credential": created}).
		AssertInvalidMessage("credential", "Unable to verify passkey. Please try again.")
	client.ActingAs(&user).Get("/register-options")
	client.ActingAs(&user).PostJSON("/register", map[string]any{"name": "Key", "credential": device.sign(created, soft)}).
		AssertInvalidMessage("credential", "Unable to register passkey. Please try again.")
	client.ActingAs(&user).PostJSON("/verify", map[string]any{"credential": map[string]any{"id": "x"}}).
		AssertInvalidMessage("credential", "Invalid credential format.")
}

func TestDeletingAPasskeyNeedsItsOwner(t *testing.T) {
	client := newApp(t, ceremonyRoutes)
	events := eventtest.New(client, eventtest.Only(passkeys.Deleted[User]{}))
	taylor := createUser(t, client, "taylor@example.com")
	abigail := createUser(t, client, "abigail@example.com")
	passkey, _ := register(t, client, newAuthenticator(t), &taylor)
	service := passkeys.From[User](client.Context())

	if err := service.Delete(client.Context(), &abigail, &passkey); !errors.Is(err, passkeys.ErrNotOwner) || web.StatusOf(err) != http.StatusForbidden {
		t.Fatalf("deleting another user's passkey: got %v, want a 403", err)
	}
	if err := service.Delete(client.Context(), &taylor, &passkey); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseEmpty("passkeys")
	events.AssertDispatched(func(e passkeys.Deleted[User]) bool { return e.Passkey.ID == passkey.ID })
}

func TestIdentityMethodsNameTheAccount(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Drivers:    options().Drivers,
		Migrations: options().Migrations,
		Packages:   []laravel.Package{passkeys.New[Member]()},
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/options", func(r *web.Request) *web.Response {
				options, err := passkeys.From[Member](r).RegistrationOptions(r, &Member{ID: 7})
				if err != nil {
					return web.Fail(err)
				}

				return web.JSON(options)
			})
		}},
	}, laraveltest.Env(map[string]string{"APP_URL": "https://example.test", "DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)

	var options struct {
		User struct {
			Name        string `json:"name"`
			DisplayName string `json:"displayName"`
		} `json:"user"`
	}
	_ = json.Unmarshal(client.Get("/options").AssertOK().JSON[json.RawMessage](), &options)
	if options.User.Name != "member-7" || options.User.DisplayName != "Member 7" {
		t.Errorf("user %+v", options.User)
	}
}

// Member names its passkey account itself.
type Member struct {
	ID int64
}

func (m Member) PasskeyUsername() string    { return "member-" + strconv.FormatInt(m.ID, 10) }
func (m Member) PasskeyDisplayName() string { return "Member " + strconv.FormatInt(m.ID, 10) }

func (Member) TableName() string { return "users" }

func (m Member) AuthIdentifier() string  { return strconv.FormatInt(m.ID, 10) }
func (Member) AuthPassword() string      { return "" }
func (Member) AuthRememberToken() string { return "" }
