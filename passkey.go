package passkeys

import (
	"encoding/json"
	"time"

	"go.laravel.com/db"
)

// Passkey is a passkey that a user registered, stored in the passkeys table.
type Passkey struct {
	ID int64 `json:"id"`
	// UserID is the ID of the user the passkey belongs to, as text: an
	// integer ID in base 10, or a text key, such as a UUID or a ULID.
	UserID       string              `json:"user_id"`
	Name         string              `json:"name"`
	CredentialID string              `json:"credential_id"`
	Credential   db.JSON[Credential] `json:"-"`
	LastUsedAt   *time.Time          `json:"last_used_at"`
	CreatedAt    time.Time           `json:"created_at"`
	UpdatedAt    time.Time           `json:"updated_at"`
}

// Authenticator returns the name of the authenticator that holds the passkey,
// such as iCloud Keychain, or "" when it's unknown.
func (p Passkey) Authenticator() string {
	return AuthenticatorName(p.Credential.V.AAGUID)
}

// AuthenticatorIcon returns the authenticator's icon for theme, "light" or
// "dark", as a data URI, or "" when it's unknown.
func (p Passkey) AuthenticatorIcon(theme string) string {
	return AuthenticatorIcon(p.Credential.V.AAGUID, theme)
}

// MarshalJSON encodes the passkey with its authenticator's name, and without
// its credential.
func (p Passkey) MarshalJSON() ([]byte, error) {
	type fields Passkey

	var authenticator *string
	if name := p.Authenticator(); name != "" {
		authenticator = &name
	}

	return json.Marshal(struct {
		fields
		Authenticator *string `json:"authenticator"`
	}{fields(p), authenticator})
}
