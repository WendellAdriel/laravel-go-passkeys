package passkeys_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/schema"
	"go.laravel.com/session"

	passkeys "github.com/WendellAdriel/laravel-go-passkeys"
)

// Account is a user whose ID is a UUID, not an integer.
type Account struct {
	ID            string    `json:"id" db:",uuid"`
	Email         string    `json:"email"`
	RememberToken *string   `json:"-"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (a Account) AuthIdentifier() string { return a.ID }
func (Account) AuthPassword() string     { return "" }

func (a Account) AuthRememberToken() string {
	if a.RememberToken == nil {
		return ""
	}

	return *a.RememberToken
}

var createAccountsTable = db.Migration{
	Name: "0001_01_01_000000_create_accounts_table",
	Run: func(ctx context.Context) error {
		err := schema.Create(ctx, "accounts", func(table *schema.Blueprint) {
			table.UUID("id").Primary()
			table.String("email").Unique()
			table.RememberToken()
			table.Timestamps()
		})
		if err != nil {
			return err
		}

		return session.CreateTable(ctx)
	},
}

// newAccountApp returns an application whose users have UUIDs.
func newAccountApp(t *testing.T) *laraveltest.Client {
	t.Helper()

	return laraveltest.New(t, laravel.Options{
		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: []db.Migration{createAccountsTable},
		Packages:   []laravel.Package{passkeys.New(func(cfg *passkeys.Config[Account]) { cfg.Throttle = nil })},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(auth.Session[Account]{})
		},
	},
		laraveltest.Env(map[string]string{"APP_URL": "https://example.test", "DATABASE_URL": "sqlite::memory:"}),
		laraveltest.RefreshDatabase,
	)
}

func createAccount(t *testing.T, client *laraveltest.Client, email string) Account {
	t.Helper()

	account := Account{Email: email}
	if err := model.Create(client.Context(), &account); err != nil {
		t.Fatal(err)
	}
	if account.ID == "" {
		t.Fatal("the account has no UUID")
	}

	return account
}

func TestUsersWithUUIDsRegisterAndLogInWithPasskeys(t *testing.T) {
	client := newAccountApp(t)
	account := createAccount(t, client, "taylor@example.com")
	device := newAuthenticator(t)

	acting := confirmed(client).ActingAs(&account)
	credential, soft := device.create(optionsOf(acting.GetJSON("/user/passkeys/options")))
	acting.PostJSON("/user/passkeys", map[string]any{"name": "MacBook", "credential": credential}).
		AssertOK().
		AssertJSONPath("status", "passkey-registered")
	client.AssertDatabaseHas("passkeys", map[string]any{"user_id": account.ID, "name": "MacBook"})

	passkeys, err := passkeys.From[Account](client.Context()).List(client.Context(), &account)
	if err != nil || len(passkeys) != 1 || passkeys[0].UserID != account.ID {
		t.Fatalf("List = %+v, %v, want the account's passkey", passkeys, err)
	}

	guest := client.NewBrowser()
	assertion := device.sign(optionsOf(guest.GetJSON("/passkeys/login/options")), soft)
	guest.PostJSON("/passkeys/login", map[string]any{"credential": assertion}).
		AssertOK().
		AssertAuthenticatedAs(&account)
}

func TestUserIDFollowsTheUsersKey(t *testing.T) {
	client := newAccountApp(t)

	columns, err := schema.Columns(client.Context(), "passkeys")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, column := range columns {
		if column.Name != "user_id" {
			continue
		}
		found = true
		if strings.Contains(strings.ToLower(column.Type), "int") {
			t.Errorf("user_id is a %s, want text for UUIDs", column.Type)
		}
	}
	if !found {
		t.Fatal("the passkeys table has no user_id")
	}

	account := createAccount(t, client, "taylor@example.com")
	passkey := passkeys.Passkey{UserID: account.ID, Name: "MacBook", CredentialID: "abc", Credential: db.NewJSON(credential("abc"))}
	if err := model.Create(client.Context(), &passkey); err != nil {
		t.Fatal(err)
	}
	if err := model.Delete(client.Context(), &account); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseEmpty("passkeys")
}

func TestUserHandlesOfIntegerIDsDontChange(t *testing.T) {
	client := newApp(t, ceremonyRoutes)
	user := createUser(t, client, "taylor@example.com")

	handle := string(decoded(t, client.ActingAs(&user).Get("/register-options").AssertOK().JSON[struct {
		User struct {
			ID string `json:"id"`
		} `json:"user"`
	}]().User.ID))

	mac := hmac.New(sha256.New, []byte(passkeys.From[User](client.Context()).Config().UserHandleSecret))
	mac.Write([]byte("users|" + user.AuthIdentifier()))
	if want := hex.EncodeToString(mac.Sum(nil)); handle != want {
		t.Errorf("the user handle is %q, want %q as before", handle, want)
	}
}
