package passkeys_test

import (
	"context"
	"strconv"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/schema"
	"go.laravel.com/session"

	passkeys "github.com/WendellAdriel/laravel-go-passkeys"
)

// User is the application's user in the package's tests.
type User struct {
	ID            int64     `json:"id"`
	Name          string    `json:"name"`
	Email         string    `json:"email"`
	Password      string    `json:"-"`
	RememberToken *string   `json:"-"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

var createUsersTable = db.Migration{
	Name: "0001_01_01_000000_create_users_table",
	Run: func(ctx context.Context) error {
		err := schema.Create(ctx, "users", func(table *schema.Blueprint) {
			table.ID()
			table.String("name")
			table.String("email").Unique()
			table.String("password")
			table.RememberToken()
			table.Timestamps()
		})
		if err != nil {
			return err
		}

		return session.CreateTable(ctx)
	},
}

// options returns an application with the package installed for User.
func options(configure ...func(cfg *passkeys.Config[User])) laravel.Options {
	return laravel.Options{
		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: []db.Migration{createUsersTable},
		Packages:   []laravel.Package{passkeys.New(configure...)},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(auth.Session[User]{})
		},
	}
}

// configured installs the package with configure.
func configured(configure ...func(cfg *passkeys.Config[User])) laraveltest.Option {
	return laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Packages = []laravel.Package{passkeys.New(configure...)}
	})
}

func newApp(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()

	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_URL":      "https://example.test",
			"DATABASE_URL": "sqlite::memory:",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, options(), with...)
}
