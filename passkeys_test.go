package passkeys_test

import (
	"context"
	"strings"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/schema"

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

// credential returns a stored credential with id.
func credential(id string) passkeys.Credential {
	return passkeys.Credential{ID: []byte(id), Type: "public-key", PublicKey: []byte("key"), UserHandle: []byte("handle")}
}
