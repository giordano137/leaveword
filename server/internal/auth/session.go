package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/giordano137/leaveword/server/internal/storage"
)

// How long a session after the password alone lasts, how recent a sign-in has
// to be for sensitive changes, and how often use is written down.
const (
	passwordStageFor = 5 * time.Minute
	freshFor         = 10 * time.Minute
	touchEvery       = time.Minute
)

// ErrSignIn is the one answer to anything that does not sign a person in.
var ErrSignIn = errors.New("not signed in")

// Lifetimes of a full session.
type Lifetimes struct {
	Idle time.Duration // without use
	Max  time.Duration // in total
}

// ParseLifetimes reads SESSION_IDLE_DAYS and SESSION_MAX_DAYS. Empty means 7 and 30.
func ParseLifetimes(idleDays, maxDays string) (Lifetimes, error) {
	days := func(value string, fallback int) (int, error) {
		if value == "" {
			return fallback, nil
		}
		n, err := strconv.Atoi(value)
		if err != nil || n < 1 || n > 90 {
			return 0, errors.New("session lifetimes are 1 to 90 days")
		}
		return n, nil
	}
	idle, err1 := days(idleDays, 7)
	max, err2 := days(maxDays, 30)
	if err := errors.Join(err1, err2); err != nil {
		return Lifetimes{}, err
	}
	const day = 24 * time.Hour
	// A shorter total simply also limits the time without use.
	return Lifetimes{Idle: time.Duration(min(idle, max)) * day, Max: time.Duration(max) * day}, nil
}

// Store is what signing in needs from the database.
type Store interface {
	AccountByEmail(ctx context.Context, email string) (storage.Account, error)
	CreateSession(ctx context.Context, s storage.Session) error
	Session(ctx context.Context, tokenHash []byte) (storage.Session, storage.Account, error)
	TouchSession(ctx context.Context, tokenHash []byte, now time.Time) error
	DeleteSession(ctx context.Context, accountID string, tokenHash []byte) error
}

// Service signs people in.
type Service struct {
	Store     Store
	Lifetimes Lifetimes
	Now       func() time.Time
	// Wait pauses after repeated failures. Nil means no pause.
	Wait func(ctx context.Context, d time.Duration) error

	failures failures

	dummyOnce sync.Once
	dummy     string
}

// NormalizeEmail is applied before an address is stored or looked up.
func NormalizeEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

// Authenticate checks email and password. An unknown or disabled account costs
// the same time as a wrong password and gets the same answer.
func (a *Service) Authenticate(ctx context.Context, email, password string) (storage.Account, error) {
	email = NormalizeEmail(email)
	// Counted now, not after the check: see reserve.
	if d := a.failures.reserve(email, a.Now()); d > 0 && a.Wait != nil {
		if err := a.Wait(ctx, d); err != nil {
			return storage.Account{}, err
		}
	}
	account, err := a.Store.AccountByEmail(ctx, email)
	if err != nil && !errors.Is(err, storage.ErrNotFound) {
		return storage.Account{}, err
	}
	hash, usable := account.PasswordHash, err == nil && account.PasswordHash != "" && account.DisabledAt.IsZero()
	if !usable {
		a.dummyOnce.Do(func() { a.dummy, _ = HashPassword(context.WithoutCancel(ctx), rand.Text()) })
		hash = a.dummy
	}
	ok, err := VerifyPassword(ctx, hash, password)
	if err != nil {
		return storage.Account{}, err
	}
	if !ok || !usable {
		return storage.Account{}, ErrSignIn
	}
	a.failures.clear(email)
	return account, nil
}

// TokenHash is how a cookie value appears in the database. The value is random
// and long, so a fast hash is enough.
func TokenHash(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

// Start creates a session and returns the value for the cookie.
func (a *Service) Start(ctx context.Context, accountID, stage, device string) (string, error) {
	now := a.Now()
	lasts := a.Lifetimes.Max
	if stage != storage.StageFull {
		stage, lasts = storage.StagePassword, passwordStageFor
	}
	token := rand.Text() + rand.Text() // 256 bits
	err := a.Store.CreateSession(ctx, storage.Session{
		TokenHash: TokenHash(token), AccountID: accountID, Stage: stage, Device: device,
		CreatedAt: now, LastSeenAt: now, VerifiedAt: now, ExpiresAt: now.Add(lasts),
	})
	if err != nil {
		return "", err
	}
	return token, nil
}

// Resume returns the session behind a cookie value, if it is still good. The
// caller has to look at the stage: only a full session may read anything.
func (a *Service) Resume(ctx context.Context, token string) (storage.Session, storage.Account, error) {
	hash := TokenHash(token)
	session, account, err := a.Store.Session(ctx, hash)
	if errors.Is(err, storage.ErrNotFound) {
		return storage.Session{}, storage.Account{}, ErrSignIn
	}
	if err != nil {
		return storage.Session{}, storage.Account{}, err
	}
	now := a.Now()
	if !now.Before(session.ExpiresAt) || now.Sub(session.LastSeenAt) >= a.Lifetimes.Idle || !account.DisabledAt.IsZero() {
		return storage.Session{}, storage.Account{}, ErrSignIn
	}
	if now.Sub(session.LastSeenAt) >= touchEvery {
		if err := a.Store.TouchSession(ctx, hash, now); err != nil {
			return storage.Session{}, storage.Account{}, err
		}
		session.LastSeenAt = now
	}
	return session, account, nil
}

// Complete ends the password stage after the second step: the old session is
// gone and a full one with a new value takes its place.
func (a *Service) Complete(ctx context.Context, token string) (string, error) {
	session, account, err := a.Resume(ctx, token)
	if err != nil {
		return "", err
	}
	if session.Stage != storage.StagePassword {
		return "", ErrSignIn
	}
	// Deleting first lets only one of two parallel requests continue.
	if err := a.Store.DeleteSession(ctx, account.ID, session.TokenHash); err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			return "", ErrSignIn
		}
		return "", err
	}
	return a.Start(ctx, account.ID, storage.StageFull, session.Device)
}

// Fresh reports whether the person proved who they are recently enough for a
// sensitive change.
func (a *Service) Fresh(s storage.Session) bool {
	return s.Stage == storage.StageFull && a.Now().Sub(s.VerifiedAt) < freshFor
}
