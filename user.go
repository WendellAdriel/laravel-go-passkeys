package passkeys

import (
	"cmp"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"reflect"
	"strconv"

	"github.com/go-webauthn/webauthn/webauthn"
)

// userID returns user's ID, which Register checked is an integer.
func userID[U any](user *U) int64 {
	id := reflect.ValueOf(user).Elem().FieldByName("ID")
	if id.CanInt() {
		return id.Int()
	}

	return int64(id.Uint()) //nolint:gosec // IDs fit in the passkeys table's integer user_id.
}

// username returns the account name authenticators show under the display
// name: user's PasskeyUsername, or else its Email, or else its ID.
func username[U any](user *U) string {
	if named, ok := any(user).(interface{ PasskeyUsername() string }); ok {
		return named.PasskeyUsername()
	}

	return cmp.Or(stringField(user, "Email"), strconv.FormatInt(userID(user), 10))
}

// displayName returns the name authenticators show for user's account: its
// PasskeyDisplayName, or else its Name, or else its Email, or else its ID.
func displayName[U any](user *U) string {
	if named, ok := any(user).(interface{ PasskeyDisplayName() string }); ok {
		return named.PasskeyDisplayName()
	}

	return cmp.Or(stringField(user, "Name"), stringField(user, "Email"), strconv.FormatInt(userID(user), 10))
}

func stringField[U any](user *U, name string) string {
	field := reflect.ValueOf(user).Elem().FieldByName(name)
	if field.Kind() == reflect.String {
		return field.String()
	}

	return ""
}

// userHandle returns the opaque handle that user's passkeys store: a hex HMAC
// of the users table and ID, as Laravel's PHP passkeys package derives it.
// It's hex because some platforms treat the handle as text and corrupt raw
// bytes.
func (p *Passkeys[U]) userHandle(user *U) []byte {
	mac := hmac.New(sha256.New, []byte(p.config.UserHandleSecret))
	mac.Write([]byte(tableOf[U]() + "|" + strconv.FormatInt(userID(user), 10)))

	return []byte(hex.EncodeToString(mac.Sum(nil)))
}

// account is a user as the WebAuthn ceremonies see it.
type account struct {
	handle      []byte
	name        string
	displayName string
	credentials []webauthn.Credential
}

func (a account) WebAuthnID() []byte                         { return a.handle }
func (a account) WebAuthnName() string                       { return a.name }
func (a account) WebAuthnDisplayName() string                { return a.displayName }
func (a account) WebAuthnCredentials() []webauthn.Credential { return a.credentials }
