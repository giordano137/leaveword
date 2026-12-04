// Package formtoken signs the time at which a form was handed out, so that the
// server can measure how long filling it in took without storing anything per
// visitor.
package formtoken

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"strconv"
	"strings"
	"time"
)

// Sign returns a token for one form.
func Sign(key []byte, formID string, issued time.Time) string {
	stamp := strconv.FormatInt(issued.UnixMilli(), 10)
	return stamp + "." + base64.RawURLEncoding.EncodeToString(mac(key, formID, stamp))
}

// Issued returns when a token was signed. ok is false for anything that was not
// signed with this key for this form.
func Issued(key []byte, formID, token string) (issued time.Time, ok bool) {
	stamp, sig, found := strings.Cut(token, ".")
	if !found {
		return time.Time{}, false
	}
	got, err := base64.RawURLEncoding.DecodeString(sig)
	if err != nil || !hmac.Equal(got, mac(key, formID, stamp)) {
		return time.Time{}, false
	}
	ms, err := strconv.ParseInt(stamp, 10, 64)
	if err != nil {
		return time.Time{}, false
	}
	return time.UnixMilli(ms), true
}

// mac separates the two parts with a zero byte, which neither contains.
func mac(key []byte, formID, stamp string) []byte {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(formID + "\x00" + stamp))
	return h.Sum(nil)
}
