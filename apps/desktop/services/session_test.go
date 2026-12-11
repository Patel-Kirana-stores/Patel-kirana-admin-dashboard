package services

import (
	"errors"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
)

// signedIn returns a session already unlocked as actor that never idles out.
func signedIn(actor auth.Actor, name string) *Session {
	s := NewSession(func() time.Time { return testutil.T0 }, 0)
	s.Unlock(auth.Person{ID: actor.Person, Name: name, Role: actor.Role})
	return s
}

func TestSession_StartsLockedAndUnlocks(t *testing.T) {
	t.Parallel()
	s := NewSession(func() time.Time { return testutil.T0 }, time.Minute)
	if _, err := s.Actor(); !errors.Is(err, errLocked) {
		t.Fatalf("new session Actor() err = %v, want locked", err)
	}
	p := auth.Person{ID: testutil.ID[ids.PersonID](1), Name: "Mehul", Role: auth.RoleHelper}
	s.Unlock(p)
	a, err := s.Actor()
	if err != nil || a.Person != p.ID || a.Role != auth.RoleHelper || s.Name() != "Mehul" {
		t.Fatalf("after unlock: %+v %v %q", a, err, s.Name())
	}
	s.Lock()
	if _, err := s.Actor(); !errors.Is(err, errLocked) || s.Name() != "" {
		t.Fatalf("after lock: err = %v, name %q", err, s.Name())
	}
}

func TestSession_LocksAfterIdle(t *testing.T) {
	t.Parallel()
	now := testutil.T0
	s := NewSession(func() time.Time { return now }, 10*time.Minute)
	s.Unlock(auth.Person{ID: testutil.ID[ids.PersonID](1), Name: "Owner", Role: auth.RoleOwner})
	now = now.Add(9 * time.Minute)
	if _, err := s.Actor(); err != nil {
		t.Fatalf("9 idle minutes: %v", err)
	}
	// Each call is activity, so the clock restarts from here.
	now = now.Add(10 * time.Minute)
	if _, err := s.Actor(); err != nil {
		t.Fatalf("10 minutes after the last call: %v", err)
	}
	now = now.Add(10*time.Minute + time.Second)
	if _, err := s.Actor(); !errors.Is(err, errLocked) {
		t.Fatalf("past the idle time: err = %v, want locked", err)
	}
	if _, err := s.Actor(); !errors.Is(err, errLocked) {
		t.Fatal("stays locked")
	}
}

func TestSession_SetIdleAndRename(t *testing.T) {
	t.Parallel()
	s := NewSession(func() time.Time { return testutil.T0 }, time.Minute)
	s.SetIdle(5 * time.Minute)
	if s.Idle() != 5*time.Minute {
		t.Fatalf("Idle() = %v", s.Idle())
	}
	me := auth.Person{ID: testutil.ID[ids.PersonID](1), Name: "Owner", Role: auth.RoleOwner}
	s.Rename(me) // locked: ignored
	if s.Name() != "" {
		t.Fatal("rename while locked changed the name")
	}
	s.Unlock(me)
	s.Rename(auth.Person{ID: testutil.ID[ids.PersonID](2), Name: "Other"})
	if s.Name() != "Owner" {
		t.Fatal("renaming someone else changed my name")
	}
	me.Name = "Suresh Patel"
	s.Rename(me)
	if s.Name() != "Suresh Patel" {
		t.Fatalf("Name() = %q", s.Name())
	}
}
