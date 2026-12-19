package passkeys_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
	"time"
	"uuid"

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

func TestTheSettingsFollowTheApplication(t *testing.T) {
	client := newApp(t, laraveltest.Env(map[string]string{"APP_KEY": "base64:c2VjcmV0"}))

	cfg := passkeys.From[User](client.Context()).Config()
	if cfg.RelyingPartyID != "example.test" {
		t.Errorf("RelyingPartyID = %q, want example.test", cfg.RelyingPartyID)
	}
	if len(cfg.AllowedOrigins) != 1 || cfg.AllowedOrigins[0] != "https://example.test" {
		t.Errorf("AllowedOrigins = %q, want [https://example.test]", cfg.AllowedOrigins)
	}
	if cfg.UserHandleSecret != "base64:c2VjcmV0" {
		t.Errorf("UserHandleSecret = %q, want APP_KEY", cfg.UserHandleSecret)
	}
	if cfg.Timeout != time.Minute {
		t.Errorf("Timeout = %s, want 1m", cfg.Timeout)
	}
}

func TestTheEnvironmentAndCodeChangeTheSettings(t *testing.T) {
	//nolint:gosec // The user handle secret is a test value.
	client := laraveltest.New(t, options(func(cfg *passkeys.Config[User]) {
		cfg.Timeout = 2 * time.Minute
	}), laraveltest.Env(map[string]string{
		"APP_URL":                     "https://example.test",
		"DATABASE_URL":                "sqlite::memory:",
		"PASSKEYS_RELYING_PARTY_ID":   "example.com",
		"PASSKEYS_ALLOWED_ORIGINS":    "https://example.com, https://app.example.com",
		"PASSKEYS_USER_HANDLE_SECRET": "handles",
		"PASSKEYS_TIMEOUT":            "90s",
	}))

	cfg := passkeys.From[User](client.Context()).Config()
	if cfg.RelyingPartyID != "example.com" || cfg.UserHandleSecret != "handles" {
		t.Errorf("got %q and %q, want the environment's values", cfg.RelyingPartyID, cfg.UserHandleSecret)
	}
	if strings.Join(cfg.AllowedOrigins, " ") != "https://example.com https://app.example.com" {
		t.Errorf("AllowedOrigins = %q", cfg.AllowedOrigins)
	}
	if cfg.Timeout != 2*time.Minute {
		t.Errorf("Timeout = %s, want the code's 2m over the environment's 90s", cfg.Timeout)
	}
}

// NoID is a user type that logs in but has no ID for passkeys.
type NoID struct{ Email string }

func (u NoID) AuthIdentifier() string  { return u.Email }
func (NoID) AuthPassword() string      { return "" }
func (NoID) AuthRememberToken() string { return "" }

func TestAMisconfigurationStopsTheApplication(t *testing.T) {
	tests := map[string]struct {
		packages []laravel.Package
		env      map[string]string
		want     string
	}{
		"no relying party": {
			packages: []laravel.Package{passkeys.New(func(cfg *passkeys.Config[User]) { cfg.RelyingPartyID = "" })},
			want:     "PASSKEYS_RELYING_PARTY_ID",
		},
		"no origins": {
			packages: []laravel.Package{passkeys.New(func(cfg *passkeys.Config[User]) { cfg.AllowedOrigins = nil })},
			want:     "PASSKEYS_ALLOWED_ORIGINS",
		},
		"a timeout that isn't positive": {
			packages: []laravel.Package{passkeys.New[User]()},
			env:      map[string]string{"PASSKEYS_TIMEOUT": "0s"},
			want:     "PASSKEYS_TIMEOUT",
		},
		"a timeout that isn't a duration": {
			packages: []laravel.Package{passkeys.New[User]()},
			env:      map[string]string{"PASSKEYS_TIMEOUT": "soon"},
			want:     "PASSKEYS_TIMEOUT",
		},
		"a user without an ID": {
			packages: []laravel.Package{passkeys.New[NoID]()},
			want:     "an ID field of an integer, string or UUID type",
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			vars := map[string]string{"APP_URL": "https://example.test", "APP_KEY": "secret"}
			for key, value := range test.env {
				vars[key] = value
			}
			env := config.NewEnv(vars)

			_, err := laravel.New(laravel.Options{Config: config.FromEnv(env), Env: env, Packages: test.packages})
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("got %v, want an error naming %s", err, test.want)
			}
		})
	}
}

func TestAnApplicationWithoutAKeyStarts(t *testing.T) {
	// key:generate runs in the application it sets APP_KEY for.
	env := config.NewEnv(map[string]string{"APP_URL": "https://example.test", "DATABASE_URL": "sqlite::memory:"})
	opts := options()
	opts.Config, opts.Env = config.FromEnv(env), env

	app, err := laravel.New(opts)
	if err != nil {
		t.Fatalf("laravel.New without APP_KEY = %v, want an application that can run key:generate", err)
	}
	t.Cleanup(func() { _ = app.Close() })
}

func TestTheMigrationKeepsATableThePHPPackageCreated(t *testing.T) {
	phpMigration := db.Migration{
		Name: "2025_06_01_120000_create_passkeys_table",
		Run: func(ctx context.Context) error {
			return schema.Create(ctx, "passkeys", func(table *schema.Blueprint) {
				table.ID()
				table.ForeignID("user_id").Constrained().CascadeOnDelete()
				table.String("name")
				table.String("credential_id").Unique()
				table.JSON("credential")
				table.Timestamp("last_used_at").Nullable()
				table.Timestamps()
			})
		},
	}

	client := newApp(t, laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Migrations = append(options.Migrations, phpMigration)
	}))

	client.AssertDatabaseEmpty("passkeys")
}

func TestPasskeysDisappearWithTheirUser(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()

	user := User{Name: "Taylor", Email: "taylor@example.com", Password: "secret"}
	if err := model.Create(ctx, &user); err != nil {
		t.Fatal(err)
	}
	passkey := passkeys.Passkey{UserID: user.AuthIdentifier(), Name: "MacBook", CredentialID: "abc", Credential: db.NewJSON(credential("abc"))}
	if err := model.Create(ctx, &passkey); err != nil {
		t.Fatal(err)
	}
	duplicate := passkeys.Passkey{UserID: user.AuthIdentifier(), Name: "Copy", CredentialID: "abc", Credential: db.NewJSON(credential("abc"))}
	if err := model.Create(ctx, &duplicate); err == nil {
		t.Error("created a second passkey with the same credential ID")
	}

	if err := model.Delete(ctx, &user); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseEmpty("passkeys")
}

func TestUsersWithTextIDsRegisterAndLogInWithPasskeys(t *testing.T) {
	t.Run("a string tagged uuid", testTextIDs[StringUUIDUser](func(table *schema.Blueprint) { table.UUID("id").Primary() }))
	t.Run("a uuid.UUID", testTextIDs[UUIDUser](func(table *schema.Blueprint) { table.UUID("id").Primary() }))
	t.Run("a string tagged ulid", testTextIDs[ULIDUser](func(table *schema.Blueprint) { table.ULID("id").Primary() }))
}

// testTextIDs registers, lists, logs in with, and deletes with its user a
// passkey of a U, whose users table has the id column that key adds.
func testTextIDs[U auth.Authenticatable](key func(table *schema.Blueprint)) func(t *testing.T) {
	return func(t *testing.T) {
		usersTable := db.Migration{
			Name: "0001_01_01_000000_create_users_table",
			Run: func(ctx context.Context) error {
				if err := schema.Create(ctx, "users", key); err != nil {
					return err
				}

				return session.CreateTable(ctx)
			},
		}
		client := laraveltest.New(t, laravel.Options{
			Drivers:    []db.Driver{sqlite.Driver},
			Migrations: []db.Migration{usersTable},
			Packages:   []laravel.Package{passkeys.New(func(cfg *passkeys.Config[U]) { cfg.Throttle = nil })},
			Middleware: func(m *laravel.Middleware, _ *config.Config) { m.Web.Append(auth.Session[U]{}) },
		},
			laraveltest.Env(map[string]string{"APP_URL": "https://example.test", "DATABASE_URL": "sqlite::memory:"}),
			laraveltest.RefreshDatabase,
		)
		ctx := client.Context()

		columns, err := schema.Columns(ctx, "passkeys")
		if err != nil {
			t.Fatal(err)
		}
		userIDType := ""
		for _, column := range columns {
			if column.Name == "user_id" {
				userIDType = strings.ToLower(column.Type)
			}
		}
		if userIDType == "" || strings.Contains(userIDType, "int") {
			t.Errorf("user_id is %q, want a text column for text IDs", userIDType)
		}

		var user U
		if err := model.Create(ctx, &user); err != nil {
			t.Fatal(err)
		}
		device := newAuthenticator(t)
		acting := confirmed(client).ActingAs(&user)
		created, soft := device.create(optionsOf(acting.GetJSON("/user/passkeys/options")))
		acting.PostJSON("/user/passkeys", map[string]any{"name": "MacBook", "credential": created}).AssertOK()

		mac := hmac.New(sha256.New, []byte(passkeys.From[U](ctx).Config().UserHandleSecret))
		mac.Write([]byte("users|" + user.AuthIdentifier()))
		if handle, want := string(soft.userHandle), hex.EncodeToString(mac.Sum(nil)); handle != want {
			t.Errorf("the user handle is %q, want %q, the PHP package's HMAC of the table and ID", handle, want)
		}

		list, err := passkeys.From[U](ctx).List(ctx, &user)
		if err != nil || len(list) != 1 || list[0].UserID != user.AuthIdentifier() {
			t.Fatalf("List = %+v, %v, want one passkey of user %q", list, err, user.AuthIdentifier())
		}

		guest := client.NewBrowser()
		assertion := device.sign(optionsOf(guest.GetJSON("/passkeys/login/options")), soft)
		guest.PostJSON("/passkeys/login", map[string]any{"credential": assertion}).
			AssertOK().
			AssertAuthenticatedAs(&user)

		if err := model.Delete(ctx, &user); err != nil {
			t.Fatal(err)
		}
		client.AssertDatabaseEmpty("passkeys")
	}
}

// StringUUIDUser is a user whose ID is a UUID in a string.
type StringUUIDUser struct {
	ID string `db:",uuid"`
}

func (StringUUIDUser) TableName() string         { return "users" }
func (u StringUUIDUser) AuthIdentifier() string  { return u.ID }
func (StringUUIDUser) AuthPassword() string      { return "" }
func (StringUUIDUser) AuthRememberToken() string { return "" }

// UUIDUser is a user whose ID is a uuid.UUID.
type UUIDUser struct {
	ID uuid.UUID
}

func (UUIDUser) TableName() string         { return "users" }
func (u UUIDUser) AuthIdentifier() string  { return u.ID.String() }
func (UUIDUser) AuthPassword() string      { return "" }
func (UUIDUser) AuthRememberToken() string { return "" }

// ULIDUser is a user whose ID is a ULID.
type ULIDUser struct {
	ID string `db:",ulid"`
}

func (ULIDUser) TableName() string         { return "users" }
func (u ULIDUser) AuthIdentifier() string  { return u.ID }
func (ULIDUser) AuthPassword() string      { return "" }
func (ULIDUser) AuthRememberToken() string { return "" }

// credential returns a stored credential with id.
func credential(id string) passkeys.Credential {
	return passkeys.Credential{ID: []byte(id), Type: "public-key", PublicKey: []byte("key"), UserHandle: []byte("handle")}
}
