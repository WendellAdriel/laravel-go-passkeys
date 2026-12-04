package passkeys

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
)

// Credential is the public key credential stored with a passkey. Its JSON form
// matches the credential records of Laravel's PHP passkeys package, so both
// can read the same passkeys table.
type Credential struct {
	// ID is the credential ID the authenticator generated.
	ID []byte
	// Type is the credential type, which is always "public-key".
	Type string
	// Transports are how the browser reached the authenticator, such as
	// "internal" or "hybrid".
	Transports []string
	// AttestationType is the kind of attestation the authenticator gave.
	AttestationType string
	// TrustPath is the attestation's trust path, kept as stored.
	TrustPath json.RawMessage
	// AAGUID identifies the authenticator's model, such as iCloud Keychain.
	AAGUID string
	// PublicKey is the COSE-encoded public key that verifies signatures.
	PublicKey []byte
	// UserHandle is the opaque user handle the authenticator stores.
	UserHandle []byte
	// Counter is the authenticator's signature counter.
	Counter uint32
	// OtherUI is extra data from the authenticator, kept as stored.
	OtherUI json.RawMessage
	// BackupEligible reports whether the passkey can sync between devices.
	BackupEligible *bool
	// BackupStatus reports whether the passkey is synced between devices.
	BackupStatus *bool
	// UVInitialized reports whether the passkey has verified its user.
	UVInitialized *bool
}

// record is the stored JSON form of a [Credential].
type record struct {
	PublicKeyCredentialID string          `json:"publicKeyCredentialId"`
	Type                  string          `json:"type"`
	Transports            []string        `json:"transports"`
	AttestationType       string          `json:"attestationType"`
	TrustPath             json.RawMessage `json:"trustPath"`
	AAGUID                string          `json:"aaguid"`
	CredentialPublicKey   string          `json:"credentialPublicKey"`
	UserHandle            string          `json:"userHandle"`
	Counter               uint32          `json:"counter"`
	OtherUI               json.RawMessage `json:"otherUI,omitempty"`
	BackupEligible        *bool           `json:"backupEligible,omitempty"`
	BackupStatus          *bool           `json:"backupStatus,omitempty"`
	UVInitialized         *bool           `json:"uvInitialized,omitempty"`
}

// MarshalJSON encodes the credential with base64url binary fields.
func (c Credential) MarshalJSON() ([]byte, error) {
	transports := c.Transports
	if transports == nil {
		transports = []string{}
	}
	trustPath := c.TrustPath
	if len(trustPath) == 0 {
		trustPath = json.RawMessage("[]")
	}

	return json.Marshal(record{
		PublicKeyCredentialID: encode(c.ID),
		Type:                  c.Type,
		Transports:            transports,
		AttestationType:       c.AttestationType,
		TrustPath:             trustPath,
		AAGUID:                c.AAGUID,
		CredentialPublicKey:   encode(c.PublicKey),
		UserHandle:            encode(c.UserHandle),
		Counter:               c.Counter,
		OtherUI:               nullAsEmpty(c.OtherUI),
		BackupEligible:        c.BackupEligible,
		BackupStatus:          c.BackupStatus,
		UVInitialized:         c.UVInitialized,
	})
}

// UnmarshalJSON decodes a stored credential.
func (c *Credential) UnmarshalJSON(data []byte) error {
	var r record
	if err := json.Unmarshal(data, &r); err != nil {
		return err
	}

	id, idErr := decode("publicKeyCredentialId", r.PublicKeyCredentialID)
	publicKey, keyErr := decode("credentialPublicKey", r.CredentialPublicKey)
	userHandle, handleErr := decode("userHandle", r.UserHandle)
	if err := errors.Join(idErr, keyErr, handleErr); err != nil {
		return err
	}

	*c = Credential{
		ID:              id,
		Type:            r.Type,
		Transports:      r.Transports,
		AttestationType: r.AttestationType,
		TrustPath:       r.TrustPath,
		AAGUID:          r.AAGUID,
		PublicKey:       publicKey,
		UserHandle:      userHandle,
		Counter:         r.Counter,
		OtherUI:         nullAsEmpty(r.OtherUI),
		BackupEligible:  r.BackupEligible,
		BackupStatus:    r.BackupStatus,
		UVInitialized:   r.UVInitialized,
	}

	return nil
}

// encode returns data in unpadded base64url, as credential IDs are sent.
func encode(data []byte) string {
	return base64.RawURLEncoding.EncodeToString(data)
}

// decode reads the field called name from unpadded or padded base64url, or
// standard base64.
func decode(name, text string) ([]byte, error) {
	if text == "" {
		return nil, fmt.Errorf("passkeys: the credential has no %s", name)
	}
	for _, encoding := range []*base64.Encoding{base64.RawURLEncoding, base64.URLEncoding, base64.RawStdEncoding, base64.StdEncoding} {
		if data, err := encoding.DecodeString(text); err == nil {
			return data, nil
		}
	}

	return nil, fmt.Errorf("passkeys: the credential's %s isn't base64", name)
}

func nullAsEmpty(raw json.RawMessage) json.RawMessage {
	if string(raw) == "null" {
		return nil
	}

	return raw
}
