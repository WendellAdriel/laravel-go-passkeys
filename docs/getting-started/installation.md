# Installation

- [Installing the package](#installing-the-package)
- [Running the migration](#running-the-migration)
- [Preparing the user model](#preparing-the-user-model)
- [Sharing a database with a PHP application](#sharing-a-database-with-a-php-application)
- [Next steps](#next-steps)

## Installing the package

You may add the package to your application's module with `go get`:

```shell
go get github.com/WendellAdriel/laravel-go-passkeys
```

Then list it in the `Packages` of your application options, usually in `bootstrap/app.go`, with your user model as its type argument:

```go
package bootstrap

import (
	laravel "go.laravel.com"

	passkeys "github.com/WendellAdriel/laravel-go-passkeys"

	"app/models"
)

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{passkeys.New[models.User]()},
		// ...
	}
}
```

At startup, the package reads its [configuration](configuration.md), adds its migration, and registers its [routes](../reference/routes.md) in the web group. If a setting keeps passkeys from working, such as a `PASSKEYS_TIMEOUT` of `0s`, the application refuses to start and names the setting to fix.

The routes read the signed-in user and log users in through the `auth.Session` guard, so the web middleware group must run that guard for the same model. The Laravel Go starter applications already have it:

```go
Middleware: func(m *laravel.Middleware, _ *config.Config) {
	m.Web.Append(auth.Session[models.User]{})
},
```

## Running the migration

The package adds a migration that creates the `passkeys` table. Run it with your other migrations:

```shell
laravel migrate
```

Each row belongs to a user through `user_id` and is deleted with its user. The table name of the user model decides which table `user_id` references. Its `ID` field decides the column type: a big integer for an integer ID, a UUID column for a `uuid.UUID` or a string tagged `db:",uuid"`, a ULID column for a string tagged `db:",ulid"`, and a string column for any other text. Laravel's `foreignIdFor` picks the same types, except that it makes a UUID column for any other text too, which PostgreSQL refuses for keys that aren't UUIDs.

## Preparing the user model

The package logs users in through the `auth.Session` guard, so the user model must implement `auth.Authenticatable`, as Laravel Go 0.3.0 requires for any login. The Laravel Go starter applications already do. If your model predates 0.3.0, add the three methods with value receivers, as [Laravel Go's authentication guide](https://laravel.com/go/docs/authentication) shows:

```go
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
```

The package also reads a few fields from the user model by name:

| Field | Required | Used for |
| --- | --- | --- |
| `ID` | Yes | The key passkeys belong to: an integer, a string, or a `uuid.UUID`. |
| `Email` | No | The account name the device shows. |
| `Name` | No | The display name the device shows. |

The account name is the `Email`, or the user's ID when it's empty. The display name is the `Name`, then the `Email`, then the ID. To choose the names yourself, add `PasskeyUsername` and `PasskeyDisplayName` methods to the model:

```go
func (u User) PasskeyUsername() string {
	return u.Username
}

func (u User) PasskeyDisplayName() string {
	return u.FirstName + " " + u.LastName
}
```

Devices show these names when the user picks a passkey. Changing them later doesn't change passkeys the user already has.

## Sharing a database with a PHP application

The package stores passkeys the way Laravel's PHP passkeys package does, so a Go application and a PHP application can sign in with the same passkeys from one database. Its user handles, the IDs that devices keep for each account, match the PHP package's for the same users table, ID, and secret. Give both applications the same `APP_KEY`, or the same `PASSKEYS_USER_HANDLE_SECRET`, so a passkey registered in either one gets the same handle.

If the PHP application already created the `passkeys` table, the Go migration leaves it as it is.

## Next steps

- [Configuration](configuration.md)
- [The frontend](frontend.md)
