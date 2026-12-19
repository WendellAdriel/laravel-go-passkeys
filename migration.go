package passkeys

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"
)

// migration creates the passkeys table, whose rows belong to users in
// usersTable and disappear with them. Like Laravel's foreignIdFor, user_id
// follows the type of the users' key.
func migration(usersTable string, key userKey) db.Migration {
	return db.Migration{
		Name: "2026_12_04_000000_create_passkeys_table",
		Run: func(ctx context.Context) error {
			// A database that Laravel's PHP passkeys package migrated already has the table.
			exists, err := schema.HasTable(ctx, "passkeys")
			if err != nil || exists {
				return err
			}

			return schema.Create(ctx, "passkeys", func(table *schema.Blueprint) {
				table.ID()
				key.column(table, "user_id").References(usersTable).CascadeOnDelete()
				table.String("name")
				table.String("credential_id").Unique()
				table.JSON("credential")
				table.Timestamp("last_used_at").Nullable()
				table.Timestamps()

				table.Index("user_id")
			})
		},
	}
}

// tableOf returns the table of model type M, as the model package names it.
func tableOf[M any]() string {
	if named, ok := any(new(M)).(interface{ TableName() string }); ok {
		return named.TableName()
	}

	return db.TableName(reflect.TypeFor[M]().Name())
}

// userKey is the kind of key a user model has, which decides user_id's type.
type userKey int

const (
	integerKey userKey = iota
	uuidKey
	ulidKey
	textKey
)

// userKeyOf returns the kind of U's key: an integer, a UUID (a uuid.UUID, or
// a string tagged db:",uuid"), a ULID (a string tagged db:",ulid"), or any
// other text.
func userKeyOf[U any]() (userKey, error) {
	field, err := model.KeyField(reflect.TypeFor[U]())
	if err != nil {
		return 0, err
	}
	options := strings.Split(field.Tag.Get("db"), ",")[1:]
	kind := field.Type.Kind()
	switch {
	case kind >= reflect.Int && kind <= reflect.Uint64:
		return integerKey, nil
	case field.Type == reflect.TypeFor[uuid.UUID](), slices.Contains(options, "uuid"):
		return uuidKey, nil
	case kind == reflect.String && slices.Contains(options, "ulid"):
		return ulidKey, nil
	case kind == reflect.String:
		return textKey, nil
	}

	return 0, fmt.Errorf("%s.ID is a %s", reflect.TypeFor[U](), field.Type)
}

// column adds a column named name for a key of this kind.
func (k userKey) column(table *schema.Blueprint, name string) *db.Column {
	switch k {
	case uuidKey:
		return table.ForeignUUID(name)
	case ulidKey:
		return table.ForeignULID(name)
	case textKey:
		return table.String(name)
	}

	return table.ForeignID(name)
}
