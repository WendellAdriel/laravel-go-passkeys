package passkeys_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"testing"

	"github.com/go-webauthn/webauthn/protocol/webauthncbor"
	"github.com/google/uuid"
)

// iCloudKeychain is the AAGUID of Apple's passkeys, named Apple Passwords.
const iCloudKeychain = "fbfc3007-154e-4ecc-8c0b-6e020557d7bd"

// authenticator is a software passkey authenticator for one site.
type authenticator struct {
	t      testing.TB
	origin string
	rpID   string
	aaguid uuid.UUID
	// passkeys are the authenticator's passkeys by credential ID.
	passkeys map[string]*softPasskey
}

type softPasskey struct {
	id         []byte
	key        *ecdsa.PrivateKey
	userHandle []byte
	counter    uint32
}

func newAuthenticator(t testing.TB) *authenticator {
	return &authenticator{t: t, origin: "https://example.test", rpID: "example.test", aaguid: uuid.MustParse(iCloudKeychain), passkeys: map[string]*softPasskey{}}
}

// create answers creation options as navigator.credentials.create does, and
// returns the credential the browser sends with the new passkey.
func (a *authenticator) create(options json.RawMessage) (json.RawMessage, *softPasskey) {
	a.t.Helper()

	var opts struct {
		Challenge string `json:"challenge"`
		User      struct {
			ID string `json:"id"`
		} `json:"user"`
	}
	a.must(json.Unmarshal(options, &opts))
	key := newKey()
	passkey := &softPasskey{id: randomID(), key: key, userHandle: decoded(a.t, opts.User.ID)}
	a.passkeys[string(passkey.id)] = passkey

	attested := binary.BigEndian.AppendUint16(a.aaguid[:], uint16(len(passkey.id))) //nolint:gosec // Credential IDs are 16 bytes.
	attested = append(attested, passkey.id...)
	attested = append(attested, cosePublicKey(a.t, &key.PublicKey)...)
	object, err := webauthncbor.Marshal(map[string]any{
		"fmt":      "none",
		"attStmt":  map[string]any{},
		"authData": a.authData(0x01|0x04|0x08|0x10|0x40, 0, attested),
	})
	a.must(err)

	return a.credential(passkey.id, map[string]any{
		"clientDataJSON":    a.clientData("webauthn.create", opts.Challenge),
		"attestationObject": encoded(object),
		"transports":        []string{"internal", "hybrid"},
	}), passkey
}

// sign answers request options with passkey, as navigator.credentials.get
// does, and returns the credential the browser sends.
func (a *authenticator) sign(options json.RawMessage, passkey *softPasskey) json.RawMessage {
	a.t.Helper()

	var opts struct {
		Challenge string `json:"challenge"`
	}
	a.must(json.Unmarshal(options, &opts))
	passkey.counter++
	authData := a.authData(0x01|0x04|0x08|0x10, passkey.counter, nil)
	clientData := a.clientData("webauthn.get", opts.Challenge)
	hash := sha256.Sum256(decoded(a.t, clientData))
	digest := sha256.Sum256(append(authData, hash[:]...))
	signature, err := ecdsa.SignASN1(rand.Reader, passkey.key, digest[:])
	a.must(err)

	return a.credential(passkey.id, map[string]any{
		"clientDataJSON":    clientData,
		"authenticatorData": encoded(authData),
		"signature":         encoded(signature),
		"userHandle":        encoded(passkey.userHandle),
	})
}

func (a *authenticator) authData(flags byte, counter uint32, attested []byte) []byte {
	rpIDHash := sha256.Sum256([]byte(a.rpID))
	data := append(rpIDHash[:], flags)
	data = binary.BigEndian.AppendUint32(data, counter)

	return append(data, attested...)
}

func (a *authenticator) clientData(kind, challenge string) string {
	data, err := json.Marshal(map[string]any{"type": kind, "challenge": challenge, "origin": a.origin, "crossOrigin": false})
	a.must(err)

	return encoded(data)
}

func (a *authenticator) credential(id []byte, response map[string]any) json.RawMessage {
	data, err := json.Marshal(map[string]any{
		"id":                      encoded(id),
		"rawId":                   encoded(id),
		"type":                    "public-key",
		"response":                response,
		"clientExtensionResults":  map[string]any{},
		"authenticatorAttachment": "platform",
	})
	a.must(err)

	return data
}

func (a *authenticator) must(err error) {
	a.t.Helper()
	if err != nil {
		a.t.Fatal(err)
	}
}

func cosePublicKey(t testing.TB, key *ecdsa.PublicKey) []byte {
	t.Helper()

	point, err := key.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := webauthncbor.Marshal(map[int]any{1: 2, 3: -7, -1: 1, -2: point[1:33], -3: point[33:]})
	if err != nil {
		t.Fatal(err)
	}

	return encoded
}

// randomID returns a new credential ID. Tests replace it to reuse one.
var randomID = func() []byte { return random(16) }

func newKey() *ecdsa.PrivateKey {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		panic(err)
	}

	return key
}

func random(n int) []byte {
	data := make([]byte, n)
	_, _ = rand.Read(data)

	return data
}

func encoded(data []byte) string {
	return base64.RawURLEncoding.EncodeToString(data)
}

func decoded(t testing.TB, text string) []byte {
	t.Helper()

	data, err := base64.RawURLEncoding.DecodeString(text)
	if err != nil {
		t.Fatal(err)
	}

	return data
}
