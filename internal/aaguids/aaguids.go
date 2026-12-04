// Package aaguids maps authenticator AAGUIDs to their names and icons, from
// https://github.com/passkeydeveloper/passkey-authenticator-aaguids.
package aaguids

//go:generate go run ./sync

import (
	_ "embed"
	"encoding/json"
	"sync"
)

//go:embed aaguid.json
var source []byte

// Authenticator is an authenticator model's name and icons.
type Authenticator struct {
	Name      string `json:"name"`
	IconLight string `json:"icon_light"`
	IconDark  string `json:"icon_dark"`
}

// Find returns the authenticator with aaguid, and whether it's known.
func Find(aaguid string) (Authenticator, bool) {
	authenticator, ok := all()[aaguid]

	return authenticator, ok
}

var all = sync.OnceValue(func() map[string]Authenticator {
	var authenticators map[string]Authenticator
	if err := json.Unmarshal(source, &authenticators); err != nil {
		panic("aaguids: the embedded aaguid.json doesn't decode: " + err.Error())
	}

	return authenticators
})
