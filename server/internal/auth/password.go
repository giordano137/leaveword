// Package auth holds the rules of signing in (ADR 0015). It knows nothing about
// HTTP.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
)

// Parameters of new hashes: the baseline of OWASP. Each stored hash carries its own.
const (
	argonMemory  = 19 * 1024 // KiB
	argonTime    = 2
	argonThreads = 1
	saltLength   = 16
	keyLength    = 32
)

// Password lengths in characters. The upper bound keeps a request from being
// used to burn time.
const (
	MinPassword       = 12
	MinPasswordAlone  = 15 // without a second factor
	maxPasswordLength = 256
)

// Each hash takes 19 MiB, so only a few run at once.
var slots = make(chan struct{}, 2)

var errHash = errors.New("unreadable password hash")

// CheckPassword says whether a new password is long enough. There are no rules
// about kinds of characters.
func CheckPassword(password string, secondFactor bool) error {
	min := MinPasswordAlone
	if secondFactor {
		min = MinPassword
	}
	switch n := utf8.RuneCountInString(password); {
	case n < min:
		return fmt.Errorf("the password needs at least %d characters", min)
	case n > maxPasswordLength:
		return fmt.Errorf("the password has more than %d characters", maxPasswordLength)
	}
	return nil
}

func derive(ctx context.Context, password string, salt []byte, time, memory uint32, threads uint8, length uint32) ([]byte, error) {
	select {
	case slots <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	defer func() { <-slots }()
	return argon2.IDKey([]byte(password), salt, time, memory, threads, length), nil
}

var b64 = base64.RawStdEncoding

// HashPassword returns the hash with its parameters in the usual text form.
func HashPassword(ctx context.Context, password string) (string, error) {
	salt := make([]byte, saltLength)
	rand.Read(salt) // never fails
	key, err := derive(ctx, password, salt, argonTime, argonMemory, argonThreads, keyLength)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version,
		argonMemory, argonTime, argonThreads, b64.EncodeToString(salt), b64.EncodeToString(key)), nil
}

// VerifyPassword reports whether the password belongs to the hash.
func VerifyPassword(ctx context.Context, hash, password string) (bool, error) {
	parts := strings.Split(hash, "$")
	if len(parts) != 6 || parts[1] != "argon2id" || parts[2] != fmt.Sprintf("v=%d", argon2.Version) {
		return false, errHash
	}
	var memory, time uint32
	var threads uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &time, &threads); err != nil {
		return false, errHash
	}
	salt, err1 := b64.DecodeString(parts[4])
	want, err2 := b64.DecodeString(parts[5])
	// argon2 panics on zero values, and a damaged hash must not claim all memory.
	if err1 != nil || err2 != nil || time < 1 || time > 10 || threads < 1 || memory > 256*1024 || len(want) < 16 || len(want) > 64 {
		return false, errHash
	}
	if utf8.RuneCountInString(password) > maxPasswordLength {
		return false, nil
	}
	got, err := derive(ctx, password, salt, time, memory, threads, uint32(len(want)))
	if err != nil {
		return false, err
	}
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}
