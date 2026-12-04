package formtoken

import (
	"strings"
	"testing"
	"time"
)

func TestToken(t *testing.T) {
	key := []byte("key")
	now := time.UnixMilli(1_700_000_000_123)
	token := Sign(key, "f1", now)
	if got, ok := Issued(key, "f1", token); !ok || !got.Equal(now) {
		t.Fatalf("%v %v", got, ok)
	}
	_, sig, _ := strings.Cut(token, ".")
	for name, bad := range map[string]string{
		"empty": "", "no signature": "1700000000123", "changed time": "1600000000000." + sig,
		"broken signature": "1700000000123.!!",
	} {
		if _, ok := Issued(key, "f1", bad); ok {
			t.Errorf("accepted: %s", name)
		}
	}
	if _, ok := Issued(key, "f2", token); ok {
		t.Error("accepted for another form")
	}
	if _, ok := Issued([]byte("other"), "f1", token); ok {
		t.Error("accepted with another key")
	}
}
