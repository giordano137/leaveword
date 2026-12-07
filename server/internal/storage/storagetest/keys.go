package storagetest

import (
	"reflect"
	"testing"
	"time"

	"github.com/giordano137/leaveword/server/internal/storage"
)

func keys(t *testing.T, s storage.Store) {
	must(t, s.CreateFirstOwner(ctx, account("ada", "")), s.CreateAccount(ctx, account("eve", storage.RoleMember)))
	key := func(id, accountID string) storage.Key {
		return storage.Key{ID: []byte(id), AccountID: accountID, Name: id, Data: []byte("{}"), CreatedAt: start}
	}
	must(t, s.AddKey(ctx, key("one", "ada"), true))
	want(t, "second first key", s.AddKey(ctx, key("two", "ada"), true), storage.ErrExists)
	want(t, "known key", s.AddKey(ctx, key("one", "eve"), false), storage.ErrExists)
	must(t, s.AddKey(ctx, key("two", "ada"), false), s.UseKey(ctx, "ada", []byte("two"), []byte("new"), start))
	list, err := s.Keys(ctx, "ada")
	if err != nil || len(list) != 2 || !reflect.DeepEqual(list[0], key("one", "ada")) ||
		string(list[1].Data) != "new" || !list[1].UsedAt.Equal(start) {
		t.Fatalf("keys = %+v, %v", list, err)
	}

	codes := [][]byte{[]byte("c1"), []byte("c2")}
	must(t, s.ReplaceRecoveryCodes(ctx, "ada", [][]byte{[]byte("old")}), s.ReplaceRecoveryCodes(ctx, "ada", codes))
	want(t, "replaced code", s.UseRecoveryCode(ctx, "ada", []byte("old")), storage.ErrNotFound)
	want(t, "code of someone else", s.UseRecoveryCode(ctx, "eve", []byte("c1")), storage.ErrNotFound)
	must(t, s.UseRecoveryCode(ctx, "ada", []byte("c1")))
	want(t, "used code", s.UseRecoveryCode(ctx, "ada", []byte("c1")), storage.ErrNotFound)

	want(t, "key of someone else", s.DeleteKey(ctx, "eve", []byte("one"), false), storage.ErrNotFound)
	must(t, s.DeleteKey(ctx, "ada", []byte("one"), true))
	want(t, "last key", s.DeleteKey(ctx, "ada", []byte("two"), true), storage.ErrLastKey)
	if n, err := s.RecoveryCodesLeft(ctx, "ada"); err != nil || n != 1 {
		t.Errorf("codes left = %d, %v", n, err)
	}
	// A key may sign in alone only when its person said so, and not without a key.
	if got, _ := s.Account(ctx, "ada"); got.PasskeyLogin {
		t.Error("a new account signs in with a key alone")
	}
	must(t, s.SetPasskeyLogin(ctx, "ada", true))
	if got, _ := s.Account(ctx, "ada"); !got.PasskeyLogin {
		t.Error("the switch was not kept")
	}
	want(t, "switch of an unknown account", s.SetPasskeyLogin(ctx, "none", true), storage.ErrNotFound)
	must(t, s.DeleteKey(ctx, "ada", []byte("two"), false))
	if got, _ := s.Account(ctx, "ada"); got.PasskeyLogin {
		t.Error("the switch stays on without a key")
	}
	if n, err := s.RecoveryCodesLeft(ctx, "ada"); err != nil || n != 0 {
		t.Errorf("codes without keys = %d, %v", n, err)
	}

	must(t, s.CreateSession(ctx, session("t", "ada")))
	_, err = s.TakeChallenge(ctx, []byte("t"))
	want(t, "no challenge", err, storage.ErrNotFound)
	must(t, s.SetChallenge(ctx, []byte("t"), []byte("sign this")))
	if got, err := s.TakeChallenge(ctx, []byte("t")); err != nil || string(got) != "sign this" {
		t.Errorf("challenge = %q, %v", got, err)
	}
	_, err = s.TakeChallenge(ctx, []byte("t"))
	want(t, "answered twice", err, storage.ErrNotFound)

	// Only owners and admins without a key are signed out.
	must(t, s.CreateSession(ctx, session("v", "eve")), s.EndSessionsOfUnprotectedAdmins(ctx))
	if count(t, s, "ada") != 0 || count(t, s, "eve") != 1 {
		t.Error("wrong sessions ended")
	}
	must(t, s.CreateSession(ctx, session("u", "ada")), s.AddKey(ctx, key("keeps", "ada"), true), s.EndSessionsOfUnprotectedAdmins(ctx))
	if count(t, s, "ada") != 1 {
		t.Error("signed out an admin with a key")
	}
	must(t, s.DeleteKey(ctx, "ada", []byte("keeps"), false))

	must(t, s.AddKey(ctx, key("three", "ada"), true), s.ReplaceRecoveryCodes(ctx, "ada", codes), s.SetPasskeyLogin(ctx, "ada", true),
		s.RemoveSecondFactor(ctx, "ada"))
	if got, _ := s.Account(ctx, "ada"); got.PasskeyLogin {
		t.Error("removing the second factor left the switch on")
	}
	list, err = s.Keys(ctx, "ada")
	n, err2 := s.RecoveryCodesLeft(ctx, "ada")
	if err != nil || err2 != nil || len(list) != 0 || n != 0 || count(t, s, "ada") != 0 {
		t.Errorf("after removing: %d keys, %d codes", len(list), n)
	}

	// A sign-in with a key alone has no session to keep its challenge with.
	later := start.Add(time.Minute)
	must(t, s.SetLoginChallenge(ctx, []byte("one"), []byte("sign this"), start, later))
	if got, err := s.TakeLoginChallenge(ctx, []byte("one"), start); err != nil || string(got) != "sign this" {
		t.Errorf("login challenge = %q, %v", got, err)
	}
	_, err = s.TakeLoginChallenge(ctx, []byte("one"), start)
	want(t, "answered twice", err, storage.ErrNotFound)
	_, err = s.TakeLoginChallenge(ctx, []byte("none"), start)
	want(t, "unknown", err, storage.ErrNotFound)
	must(t, s.SetLoginChallenge(ctx, []byte("old"), []byte("x"), start, later))
	_, err = s.TakeLoginChallenge(ctx, []byte("old"), later)
	want(t, "expired", err, storage.ErrNotFound)
	// Setting the next one removes what expired and was never answered.
	must(t, s.SetLoginChallenge(ctx, []byte("old2"), []byte("x"), start, later), s.SetLoginChallenge(ctx, []byte("new"), []byte("y"), later, later.Add(time.Minute)))
	_, err = s.TakeLoginChallenge(ctx, []byte("old2"), start)
	want(t, "removed with the next one", err, storage.ErrNotFound)
	if got, err := s.TakeLoginChallenge(ctx, []byte("new"), later); err != nil || string(got) != "y" {
		t.Errorf("the next one = %q, %v", got, err)
	}
}
