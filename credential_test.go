package passkeys_test

import (
	"bytes"
	"encoding/json"
	"testing"

	passkeys "github.com/WendellAdriel/laravel-go-passkeys"
)

// phpRecord is a credential as Laravel's PHP passkeys package stores it.
const phpRecord = `{"publicKeyCredentialId":"q2l2bjk0dG9rZW4","type":"public-key","transports":["hybrid","internal"],"attestationType":"none","trustPath":[],"aaguid":"ea9b8d66-4d01-1d21-3ce4-b6b48cb575d4","credentialPublicKey":"pQECAyYgASFYIA","userHandle":"YWJj","counter":0,"backupEligible":true,"backupStatus":true,"uvInitialized":true}`

func TestACredentialReadsAndWritesThePHPPackagesRecords(t *testing.T) {
	var credential passkeys.Credential
	if err := json.Unmarshal([]byte(phpRecord), &credential); err != nil {
		t.Fatal(err)
	}
	if string(credential.UserHandle) != "abc" || credential.AAGUID != "ea9b8d66-4d01-1d21-3ce4-b6b48cb575d4" {
		t.Errorf("decoded %+v", credential)
	}

	encoded, err := json.Marshal(credential)
	if err != nil {
		t.Fatal(err)
	}
	var got, want map[string]any
	_ = json.Unmarshal(encoded, &got)
	_ = json.Unmarshal([]byte(phpRecord), &want)
	gotJSON, _ := json.Marshal(got)
	wantJSON, _ := json.Marshal(want)
	if !bytes.Equal(gotJSON, wantJSON) {
		t.Errorf("encoded\n%s\nwant\n%s", gotJSON, wantJSON)
	}
}

func TestAPasskeyNamesItsAuthenticatorAndHidesItsCredential(t *testing.T) {
	var credential passkeys.Credential
	_ = json.Unmarshal([]byte(phpRecord), &credential)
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
