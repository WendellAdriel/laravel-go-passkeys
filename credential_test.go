package passkeys_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	passkeys "github.com/WendellAdriel/laravel-go-passkeys"
)

// phpRecords are credentials as Laravel's PHP passkeys package stores them,
// written by its WebAuthn::toJson.
//
//nolint:gosec // Public keys from throwaway test credentials.
var phpRecords = map[string]string{
	"synced passkey": `{"publicKeyCredentialId":"Evwn8j4fezWZ0LNabmSc-A","type":"public-key","transports":["hybrid","internal"],"attestationType":"none","trustPath":[],"aaguid":"ea9b8d66-4d01-1d21-3ce4-b6b48cb575d4","credentialPublicKey":"bRIdFRz6-hge-Tj5lW5zON0WOZVVjgvby4EyJa7UFQEUWVfSONjLNP5CB5AkV-hdMJJoSKJZXHcGXNwYChwOb-qECdU5RcIOStvzvLA","userHandle":"MGFhMjA1NGQ4ODU1NmQ3ZTVkZjZlNTRiMDA2ODNkYWU4MGJiZDQyNjZhNWQxY2JjODlhYmFjYmY4NTZhZDg2Mg","counter":0,"backupEligible":true,"backupStatus":true,"uvInitialized":true}`,
	"attested key":   `{"publicKeyCredentialId":"y7c8VnTvSd5kQanVb1ZrDQ","type":"public-key","transports":[],"attestationType":"basic","trustPath":{"x5c":["MIIB+\/x=="]},"aaguid":"00000000-0000-0000-0000-000000000000","credentialPublicKey":"bq-IDFK8TEEj0UYnIhVYtEpzr8hQbzh3nC8Uaq3QrxZNAhtjkEP7gC0o2uloH012KJZkJ-Mm6z9Lvf0rwCEVnGIsvR2wEk7f8YRFsMQ","userHandle":"AP8","counter":7,"otherUI":{"a":"b\/c"}}`,
}

func TestACredentialReadsAndWritesThePHPPackagesRecords(t *testing.T) {
	for name, stored := range phpRecords {
		t.Run(name, func(t *testing.T) {
			var credential passkeys.Credential
			if err := json.Unmarshal([]byte(stored), &credential); err != nil {
				t.Fatal(err)
			}

			encoded, err := json.Marshal(credential)
			if err != nil {
				t.Fatal(err)
			}
			if got, want := normalized(t, encoded), normalized(t, []byte(stored)); got != want {
				t.Errorf("encoded\n%s\nwant\n%s", got, want)
			}
		})
	}
}

func TestACredentialWithoutItsKeysDoesntDecode(t *testing.T) {
	var credential passkeys.Credential
	err := json.Unmarshal([]byte(`{"type":"public-key","userHandle":"AP8","credentialPublicKey":"AP8"}`), &credential)
	if err == nil || !strings.Contains(err.Error(), "publicKeyCredentialId") {
		t.Fatalf("got %v, want an error naming publicKeyCredentialId", err)
	}
}

func TestAPasskeyNamesItsAuthenticatorAndHidesItsCredential(t *testing.T) {
	var credential passkeys.Credential
	_ = json.Unmarshal([]byte(phpRecords["synced passkey"]), &credential)
	passkey := passkeys.Passkey{ID: 1, Name: "Phone"}
	passkey.Credential.V = credential

	if passkey.Authenticator() != "Google Password Manager" {
		t.Errorf("Authenticator() = %q", passkey.Authenticator())
	}
	if passkey.AuthenticatorIcon("dark") == "" || passkey.AuthenticatorIcon("light") == "" {
		t.Error("the authenticator has no icons")
	}

	encoded, _ := json.Marshal(passkey)
	var fields map[string]any
	_ = json.Unmarshal(encoded, &fields)
	if fields["authenticator"] != "Google Password Manager" {
		t.Errorf("authenticator = %v", fields["authenticator"])
	}
	if _, ok := fields["credential"]; ok {
		t.Error("the JSON holds the credential")
	}
}

func TestUnknownAuthenticatorsHaveNoName(t *testing.T) {
	for _, aaguid := range []string{"00000000-0000-0000-0000-000000000000", "not-an-aaguid"} {
		if name := passkeys.AuthenticatorName(aaguid); name != "" {
			t.Errorf("AuthenticatorName(%q) = %q, want \"\"", aaguid, name)
		}
	}

	encoded, _ := json.Marshal(passkeys.Passkey{})
	if !bytes.Contains(encoded, []byte(`"authenticator":null`)) {
		t.Errorf("got %s, want a null authenticator", encoded)
	}
}

// normalized returns data's JSON with sorted keys, so key order and escaping
// don't matter.
func normalized(t *testing.T, data []byte) string {
	t.Helper()

	var value any
	if err := json.Unmarshal(data, &value); err != nil {
		t.Fatal(err)
	}
	encoded, _ := json.Marshal(value)

	return string(encoded)
}
