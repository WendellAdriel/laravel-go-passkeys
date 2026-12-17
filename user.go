package passkeys

import (
	"cmp"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"reflect"
	"strconv"

	"github.com/go-webauthn/webauthn/webauthn"
	"go.laravel.com/model"
)

// userID returns user's ID as text, as passkeys hold it: an integer in
// base 10, or a text key, such as a UUID or a ULID, as it is.
func userID[U any](user *U) string {
	field, err := model.KeyField(reflect.TypeFor[U]())
	if err != nil {
		return ""
	}

	return keyText(reflect.ValueOf(user).Elem().FieldByIndex(field.Index))
}

func keyText(id reflect.Value) string {
	switch {
	case id.CanInt():
		return strconv.FormatInt(id.Int(), 10)
	case id.CanUint():
		return strconv.FormatUint(id.Uint(), 10)
	case id.Kind() == reflect.String:
		return id.String()
	}
	if stringer, ok := id.Interface().(fmt.Stringer); ok {
		return stringer.String()
	}

	return fmt.Sprint(id.Interface())
}

// username returns the account name authenticators show under the display
// name: user's PasskeyUsername, or else its Email, or else its ID.
func username[U any](user *U) string {
	if named, ok := any(user).(interface{ PasskeyUsername() string }); ok {
		return named.PasskeyUsername()
	}

	return cmp.Or(stringField(user, "Email"), userID(user))
}

// displayName returns the name authenticators show for user's account: its
// PasskeyDisplayName, or else its Name, or else its Email, or else its ID.
func displayName[U any](user *U) string {
	if named, ok := any(user).(interface{ PasskeyDisplayName() string }); ok {
		return named.PasskeyDisplayName()
	}

	return cmp.Or(stringField(user, "Name"), stringField(user, "Email"), userID(user))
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
	mac.Write([]byte(tableOf[U]() + "|" + userID(user)))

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
