package passkeys

import "github.com/WendellAdriel/laravel-go-passkeys/internal/aaguids"

// AuthenticatorName returns the name of the authenticator model with aaguid,
// such as Google Password Manager, or "" when it's unknown.
func AuthenticatorName(aaguid string) string {
	if aaguid == unknownAAGUID {
		return ""
	}
	authenticator, _ := aaguids.Find(aaguid)

	return authenticator.Name
}

// AuthenticatorIcon returns the icon of the authenticator model with aaguid
// for theme, "light" or "dark", as a data URI, or "" when it's unknown.
func AuthenticatorIcon(aaguid, theme string) string {
	if aaguid == unknownAAGUID {
		return ""
	}
	authenticator, _ := aaguids.Find(aaguid)
	if theme == "dark" {
		return authenticator.IconDark
	}

	return authenticator.IconLight
}
