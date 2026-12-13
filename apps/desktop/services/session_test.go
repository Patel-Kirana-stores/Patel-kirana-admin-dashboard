package services

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/store/sqlite"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
)

// memSessions is an in-memory SessionStore that counts writes.
type memSessions struct {
	mu     sync.Mutex
	rec    *sqlite.SessionRecord
	writes int
	err    error
}

func (m *memSessions) LoadSession(context.Context) (sqlite.SessionRecord, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.err != nil {
		return sqlite.SessionRecord{}, false, m.err
	}
	if m.rec == nil {
		return sqlite.SessionRecord{}, false, nil
	}
	return *m.rec, true, nil
}

func (m *memSessions) SaveSession(_ context.Context, r sqlite.SessionRecord) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.err != nil {
		return m.err
	}
	m.rec = &r
	m.writes++
	return nil
}

func (m *memSessions) ClearSession(context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.err != nil {
		return m.err
	}
	m.rec = nil
	return nil
}

// signedIn returns a session already signed in as actor.
func signedIn(actor auth.Actor, name string) *Session {
	s := NewSession(&memSessions{}, func() time.Time { return testutil.T0 })
	if err := s.Start(context.Background(), auth.Person{ID: actor.Person, Name: name, Role: actor.Role}); err != nil {
		panic(err) // memSessions without err never fails
	}
	return s
}

var testOwner = auth.Person{ID: testutil.ID[ids.PersonID](1), Name: "Suresh", Role: auth.RoleOwner}

func TestSession_StartsSignedOutAndStarts(t *testing.T) {
	t.Parallel()
	st := &memSessions{}
	s := NewSession(st, func() time.Time { return testutil.T0 })
	if _, err := s.Actor(); !errors.Is(err, errLocked) {
		t.Fatalf("new session: %v", err)
	}
	if err := s.Start(ctx, testOwner); err != nil {
		t.Fatal(err)
	}
	a, err := s.Actor()
	if err != nil || a.Person != testOwner.ID || a.Role != auth.RoleOwner || s.Name() != "Suresh" {
		t.Fatalf("Actor = %+v %v", a, err)
	}
	if st.rec == nil || !st.rec.Started.Equal(testutil.T0) {
		t.Fatalf("not saved: %+v", st.rec)
	}
	if err := s.End(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Actor(); !errors.Is(err, errLocked) || st.rec != nil || s.Name() != "" || s.Expired() {
		t.Fatal("End didn't sign out")
	}
}

func TestSession_EndsAfterSevenDaysUnusedButNotWhileUsed(t *testing.T) {
	t.Parallel()
	st := &memSessions{}
	now := testutil.T0
	s := NewSession(st, func() time.Time { return now })
	if err := s.Start(ctx, testOwner); err != nil {
		t.Fatal(err)
	}
	for range 10 { // used every day for 10 days
		now = now.Add(24 * time.Hour)
		if _, err := s.Actor(); err != nil {
			t.Fatalf("day %v: %v", now, err)
		}
	}
	now = now.Add(7*24*time.Hour + time.Minute)
	if _, err := s.Actor(); !errors.Is(err, errLocked) || !s.Expired() {
		t.Fatalf("after 7 idle days: %v expired=%v", err, s.Expired())
	}
	if err := s.Flush(ctx); err != nil || st.rec != nil {
		t.Fatalf("flush after expiry: %v rec=%v", err, st.rec)
	}
}

func TestSession_EndsFifteenDaysAfterSignInEvenIfUsed(t *testing.T) {
	t.Parallel()
	now := testutil.T0
	s := NewSession(&memSessions{}, func() time.Time { return now })
	if err := s.Start(ctx, testOwner); err != nil {
		t.Fatal(err)
	}
	for now.Sub(testutil.T0) < 15*24*time.Hour {
		if _, err := s.Actor(); err != nil {
			t.Fatalf("at %v: %v", now.Sub(testutil.T0), err)
		}
		now = now.Add(6 * time.Hour)
	}
	now = testutil.T0.Add(15*24*time.Hour + time.Second)
	if _, err := s.Actor(); !errors.Is(err, errLocked) || !s.Expired() {
		t.Fatalf("after 15 days: %v", err)
	}
}

func TestSession_FlushWritesLastUseOnlyWhenItMoved(t *testing.T) {
	t.Parallel()
	st := &memSessions{}
	now := testutil.T0
	s := NewSession(st, func() time.Time { return now })
	if err := s.Flush(ctx); err != nil || st.writes != 0 {
		t.Fatalf("signed out flush: %v, %d writes", err, st.writes)
	}
	if err := s.Start(ctx, testOwner); err != nil {
		t.Fatal(err)
	}
	for range 50 {
		now = now.Add(10 * time.Second)
		if _, err := s.Actor(); err != nil {
			t.Fatal(err)
		}
	}
	if st.writes != 1 {
		t.Fatalf("Actor wrote to disk: %d writes", st.writes)
	}
	if err := s.Flush(ctx); err != nil || st.writes != 2 || !st.rec.LastUsed.Equal(now) {
		t.Fatalf("flush: %v, %d writes, %v", err, st.writes, st.rec.LastUsed)
	}
	if err := s.Flush(ctx); err != nil || st.writes != 2 {
		t.Fatalf("idle flush wrote again: %v %d", err, st.writes)
	}
	if _, last := s.Times(); !last.Equal(now) {
		t.Fatalf("Times last = %v", last)
	}
}

func TestSession_FlushClearsASessionThatEndedByAge(t *testing.T) {
	t.Parallel()
	st := &memSessions{}
	now := testutil.T0
	s := NewSession(st, func() time.Time { return now })
	if err := s.Start(ctx, testOwner); err != nil {
		t.Fatal(err)
	}
	now = now.Add(8 * 24 * time.Hour)
	if _, err := s.Actor(); !errors.Is(err, errLocked) {
		t.Fatal(err)
	}
	if st.rec == nil {
		t.Fatal("Actor cleared the row itself")
	}
	if err := s.Flush(ctx); err != nil || st.rec != nil {
		t.Fatalf("flush: %v, row %v", err, st.rec)
	}
	st.err = errors.New("disk")
	if err := s.Flush(ctx); err != nil {
		t.Fatalf("nothing to do, still errored: %v", err)
	}
}

func TestSession_FlushReportsStoreErrors(t *testing.T) {
	t.Parallel()
	st := &memSessions{}
	now := testutil.T0
	s := NewSession(st, func() time.Time { return now })
	if err := s.Start(ctx, testOwner); err != nil {
		t.Fatal(err)
	}
	now = now.Add(time.Minute)
	if _, err := s.Actor(); err != nil {
		t.Fatal(err)
	}
	st.err = errors.New("disk")
	if err := s.Flush(ctx); err == nil {
		t.Fatal("want an error")
	}
	now = now.Add(8 * 24 * time.Hour)
	_, _ = s.Actor() //nolint:errcheck // ends the session in memory
	if err := s.Flush(ctx); err == nil {
		t.Fatal("want an error clearing")
	}
}

func TestSession_RunFlushesOnTickAndOnExit(t *testing.T) {
	t.Parallel()
	st := &memSessions{}
	var mu sync.Mutex
	now := testutil.T0
	clock := func() time.Time { mu.Lock(); defer mu.Unlock(); return now }
	s := NewSession(st, clock)
	if err := s.Start(ctx, testOwner); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	now = now.Add(time.Minute)
	mu.Unlock()
	if _, err := s.Actor(); err != nil {
		t.Fatal(err)
	}
	runCtx, stop := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		s.Run(runCtx, time.Millisecond, slog.New(slog.DiscardHandler))
		close(done)
	}()
	deadline := time.Now().Add(5 * time.Second)
	for {
		st.mu.Lock()
		w := st.writes
		st.mu.Unlock()
		if w >= 2 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("Run never flushed")
		}
		time.Sleep(time.Millisecond) //nolint:forbidigo // polling with a deadline (AGENTS.md §12.3)
	}
	mu.Lock()
	now = now.Add(time.Minute)
	mu.Unlock()
	if _, err := s.Actor(); err != nil {
		t.Fatal(err)
	}
	stop()
	<-done
	st.mu.Lock()
	defer st.mu.Unlock()
	if !st.rec.LastUsed.Equal(testutil.T0.Add(2 * time.Minute)) {
		t.Fatalf("exit flush missing: %v", st.rec.LastUsed)
	}
}

func TestSession_ResumeAcrossRestart(t *testing.T) {
	t.Parallel()
	st := &memSessions{}
	now := testutil.T0
	clock := func() time.Time { return now }
	first := NewSession(st, clock)
	if err := first.Start(ctx, testOwner); err != nil {
		t.Fatal(err)
	}
	now = now.Add(3 * 24 * time.Hour) // the laptop was off for 3 days
	second := NewSession(st, clock)
	ok, err := second.Resume(ctx, testOwner)
	if err != nil || !ok || second.Name() != "Suresh" {
		t.Fatalf("Resume = %v %v", ok, err)
	}
	if a, err := second.Actor(); err != nil || a.Person != testOwner.ID {
		t.Fatalf("Actor after resume = %+v %v", a, err)
	}
	if started, last := second.Times(); !started.Equal(testutil.T0) || !last.Equal(now) {
		t.Fatalf("times = %v %v", started, last)
	}

	now = now.Add(8 * 24 * time.Hour) // off for 8 more days
	third := NewSession(st, clock)
	if ok, err := third.Resume(ctx, testOwner); err != nil || ok || !third.Expired() || st.rec != nil {
		t.Fatalf("old Resume = %v %v expired=%v", ok, err, third.Expired())
	}
	fourth := NewSession(st, clock)
	if ok, err := fourth.Resume(ctx, testOwner); err != nil || ok || fourth.Expired() {
		t.Fatalf("no session: %v %v %v", ok, err, fourth.Expired())
	}
}

func TestSession_ResumeRefusesAnotherPersonsSession(t *testing.T) {
	t.Parallel()
	st := &memSessions{rec: &sqlite.SessionRecord{Person: testutil.ID[ids.PersonID](9), Started: testutil.T0, LastUsed: testutil.T0}}
	s := NewSession(st, func() time.Time { return testutil.T0 })
	if ok, err := s.Resume(ctx, testOwner); err != nil || ok || s.Expired() || st.rec != nil {
		t.Fatalf("Resume = %v %v", ok, err)
	}
}

func TestSession_StoreErrors(t *testing.T) {
	t.Parallel()
	boom := errors.New("disk")
	st := &memSessions{err: boom}
	s := NewSession(st, func() time.Time { return testutil.T0 })
	if err := s.Start(ctx, testOwner); !errors.Is(err, boom) {
		t.Fatalf("Start: %v", err)
	}
	if _, err := s.Actor(); !errors.Is(err, errLocked) {
		t.Fatal("signed in despite a failed save")
	}
	if _, err := s.Resume(ctx, testOwner); !errors.Is(err, boom) {
		t.Fatalf("Resume: %v", err)
	}
	if err := s.End(ctx); !errors.Is(err, boom) {
		t.Fatalf("End: %v", err)
	}
}

func TestSession_Rename(t *testing.T) {
	t.Parallel()
	s := signedIn(auth.Actor{Person: testOwner.ID, Role: auth.RoleOwner}, "Suresh")
	s.Rename(auth.Person{ID: testutil.ID[ids.PersonID](2), Name: "Other"})
	if s.Name() != "Suresh" {
		t.Fatal("renamed by someone else's change")
	}
	s.Rename(auth.Person{ID: testOwner.ID, Name: "Suresh Bhai"})
	if s.Name() != "Suresh Bhai" {
		t.Fatalf("Name = %q", s.Name())
	}
}
