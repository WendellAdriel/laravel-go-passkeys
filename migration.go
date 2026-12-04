package passkeys

import (
	"context"
	"reflect"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// migration creates the passkeys table, whose rows belong to users in
// usersTable and disappear with them.
func migration(usersTable string) db.Migration {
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
				table.ForeignID("user_id").References(usersTable).CascadeOnDelete()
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
