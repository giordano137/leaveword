package adminapi

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/fxamacker/cbor/v2"

	"github.com/giordano137/quietform/server/internal/auth"
)

const origin = "https://q.example.org"

// authenticator stands in for a security key: an ES256 key, no attestation.
type authenticator struct {
	t       *testing.T
	key     *ecdsa.PrivateKey
	id      []byte
	counter uint32
	origin  string
}

func newAuthenticator(t *testing.T) *authenticator {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	id := make([]byte, 32)
	rand.Read(id)
	return &authenticator{t: t, key: key, id: id, origin: origin}
}

var b64 = base64.RawURLEncoding.EncodeToString

func (a *authenticator) clientData(kind string, options map[string]any) []byte {
	challenge := options["publicKey"].(map[string]any)["challenge"]
	b, _ := json.Marshal(map[string]any{"type": kind, "challenge": challenge, "origin": a.origin})
	return b
}

// data is the authenticator data: host, flags (user present), counter.
func (a *authenticator) data(flags byte, rest []byte) []byte {
	host := sha256.Sum256([]byte("q.example.org"))
	a.counter++
	out := append(host[:], flags)
	out = binary.BigEndian.AppendUint32(out, a.counter)
	return append(out, rest...)
}

func (a *authenticator) credential(response map[string]any) string {
	b, _ := json.Marshal(map[string]any{"id": b64(a.id), "rawId": b64(a.id), "type": "public-key",
		"response": response, "clientExtensionResults": map[string]any{}})
	return string(b)
}

func (a *authenticator) create(options map[string]any) string {
	point, err := a.key.PublicKey.Bytes() // 0x04, x, y
	if err != nil {
		a.t.Fatal(err)
	}
	public, _ := cbor.Marshal(map[int]any{1: 2, 3: -7, -1: 1, -2: point[1:33], -3: point[33:]})
	attested := make([]byte, 16) // no AAGUID
	attested = binary.BigEndian.AppendUint16(attested, uint16(len(a.id)))
	attested = append(append(attested, a.id...), public...)
	object, _ := cbor.Marshal(map[string]any{"fmt": "none", "attStmt": map[string]any{}, "authData": a.data(0x41, attested)})
	return a.credential(map[string]any{"clientDataJSON": b64(a.clientData("webauthn.create", options)), "attestationObject": b64(object)})
}

func (a *authenticator) get(options map[string]any) string {
	client := a.clientData("webauthn.get", options)
	data := a.data(0x01, nil)
	hash := sha256.Sum256(client)
	digest := sha256.Sum256(append(append([]byte{}, data...), hash[:]...))
	signature, err := ecdsa.SignASN1(rand.Reader, a.key, digest[:])
	if err != nil {
		a.t.Fatal(err)
	}
	return a.credential(map[string]any{"clientDataJSON": b64(client), "authenticatorData": b64(data), "signature": b64(signature)})
}

func (c *client) add(a *authenticator) (int, map[string]any) {
	c.t.Helper()
	code, options := c.do("POST", "keys/begin", "")
	if code != 200 {
		return code, options
	}
	return c.do("POST", "keys", `{"name":"Stick","credential":`+a.create(options)+`}`)
}

func (c *client) use(a *authenticator) (int, map[string]any) {
	c.t.Helper()
	code, options := c.do("POST", "second/begin", "")
	if code != 200 {
		return code, options
	}
	return c.do("POST", "second", `{"credential":`+a.get(options)+`}`)
}

func withKeys(t *testing.T, required bool) (*API, *client, *time.Time) {
	t.Helper()
	api, c, _ := setup(t, required)
	keys, err := auth.NewKeys(api.Store, origin)
	if err != nil {
		t.Fatal(err)
	}
	api.Keys = keys
	now := time.Now()
	api.Auth.Now = func() time.Time { return now }
	return api, c, &now
}

func TestKeysAndRecoveryCodes(t *testing.T) {
	_, c, now := withKeys(t, true)
	stick := newAuthenticator(t)
	c.do("POST", "setup", admin)
	partial := *c.cookie

	code, out := c.add(stick)
	if code != 201 || len(out["recoveryCodes"].([]any)) != 10 {
		t.Fatalf("add first key: %d %v", code, out)
	}
	codes := out["recoveryCodes"].([]any)
	if c.cookie.Value == partial.Value {
		t.Error("the same cookie after the second step")
	}
	_, list := c.do("GET", "keys", "")
	keys := list["keys"].([]any)
	if len(keys) != 1 || list["recoveryCodesLeft"] != 10.0 {
		t.Fatalf("keys = %v", list)
	}
	first := keys[0].(map[string]any)["id"].(string)
	if _, out := c.do("DELETE", "keys/"+first, ""); out["result"] != "last_key" {
		t.Errorf("deleted the last key of an admin: %v", out)
	}

	// The password alone now leads to the key and nothing else.
	other := &client{t: t, h: c.h}
	if _, out := other.do("POST", "session", login); out["next"] != "use_key" {
		t.Fatalf("sign in: %v", out)
	}
	if code, out := other.do("GET", "keys", ""); code != 403 {
		t.Errorf("password alone reads: %d %v", code, out)
	}
	if code, out := other.do("POST", "keys/begin", ""); code != 403 {
		t.Errorf("password alone adds a key: %d %v", code, out)
	}
	stranger := newAuthenticator(t)
	stranger.id = stick.id
	if _, out := other.use(stranger); out["result"] != "key_not_accepted" {
		t.Errorf("foreign key: %v", out)
	}
	stick.origin = "https://evil.example"
	if _, out := other.use(stick); out["result"] != "key_not_accepted" {
		t.Errorf("signed for another site: %v", out)
	}
	stick.origin = origin
	_, options := other.do("POST", "second/begin", "")
	answer := `{"credential":` + stick.get(options) + `}`
	if code, out := other.do("POST", "second", answer); code != 200 || out["account"] == nil {
		t.Fatalf("with the key: %d %v", code, out)
	}
	if _, out := other.do("POST", "second", answer); out["result"] != "already_signed_in" {
		t.Errorf("replayed: %v", out)
	}

	// A counter that goes backwards points at a copy of the key.
	clone := &client{t: t, h: c.h}
	clone.do("POST", "session", login)
	stick.counter = 0
	if _, out := clone.use(stick); out["result"] != "key_not_accepted" {
		t.Errorf("cloned key: %v", out)
	}

	// A recovery code works once, however it is typed.
	typed := strings.ToUpper(strings.ReplaceAll(codes[0].(string), "-", " "))
	if code, out := clone.do("POST", "second/recovery", `{"code":"`+typed+`"}`); code != 200 {
		t.Fatalf("recovery code: %d %v", code, out)
	}
	again := &client{t: t, h: c.h}
	again.do("POST", "session", login)
	if _, out := again.do("POST", "second/recovery", `{"code":"`+codes[0].(string)+`"}`); out["result"] != "wrong_code" {
		t.Errorf("code used twice: %v", out)
	}

	// Changes to keys need a recent sign-in.
	*now = now.Add(11 * time.Minute)
	for _, route := range [][2]string{{"POST", "keys/begin"}, {"DELETE", "keys/" + first}, {"POST", "recovery-codes"}} {
		if _, out := c.do(route[0], route[1], ""); out["result"] != "sign_in_again" {
			t.Errorf("%v: %v", route, out)
		}
	}
}

// Two sessions that only passed the password cannot both add a first key.
func TestOnlyOneFirstKey(t *testing.T) {
	_, c, _ := withKeys(t, true)
	c.do("POST", "setup", admin)
	second := &client{t: t, h: c.h}
	second.do("POST", "session", login)
	_, options := second.do("POST", "keys/begin", "")
	late := newAuthenticator(t)
	if code, out := c.add(newAuthenticator(t)); code != 201 {
		t.Fatalf("add: %d %v", code, out)
	}
	if code, out := second.do("POST", "keys", `{"name":"Mine","credential":`+late.create(options)+`}`); code != 403 {
		t.Errorf("a second first key: %d %v", code, out)
	}
}

// A key is required for whoever has one, also if admins may do without.
func TestOptionalKeyStaysRequiredOnceAdded(t *testing.T) {
	_, c, _ := withKeys(t, false)
	c.do("POST", "setup", admin)
	stick := newAuthenticator(t)
	if code, out := c.add(stick); code != 201 {
		t.Fatalf("add: %d %v", code, out)
	}
	other := &client{t: t, h: c.h}
	if _, out := other.do("POST", "session", login); out["next"] != "use_key" {
		t.Errorf("sign in: %v", out)
	}
}

func TestPublicURL(t *testing.T) {
	for url, ok := range map[string]bool{"https://q.example.org": true, "https://q.example.org/": true, "http://localhost:8080": true,
		"http://q.example.org": false, "https://q.example.org/admin": false, "q.example.org": false, "": false} {
		if _, err := auth.NewKeys(nil, url); (err == nil) != ok {
			t.Errorf("%q: %v", url, err)
		}
	}
}
