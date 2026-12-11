package auth

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
)

// memStore is an in-memory PeopleStore.
type memStore struct {
	mu       sync.Mutex
	people   []StoredPerson
	failures map[ids.PersonID]struct {
		n     int
		until time.Time
	}
	changes []PersonChange
	audits  []AuditEvent
	err     error
}

func (m *memStore) People(context.Context, ids.StoreID) ([]StoredPerson, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.err != nil {
		return nil, m.err
	}
	return slices.Clone(m.people), nil
}

func (m *memStore) SavePerson(_ context.Context, c PersonChange) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.err != nil {
		return m.err
	}
	m.changes = append(m.changes, c)
	m.audits = append(m.audits, c.Audit)
	if c.New {
		m.people = append(m.people, StoredPerson{Person: c.Person, PINHash: c.PINHash})
		m.people[len(m.people)-1].HasPIN = len(c.PINHash) > 0
		return nil
	}
	for i := range m.people {
		if m.people[i].ID == c.Person.ID {
			hash := m.people[i].PINHash
			if c.PINHash != nil {
				hash = c.PINHash
			}
			m.people[i] = StoredPerson{Person: c.Person, PINHash: hash}
			m.people[i].HasPIN = len(hash) > 0
			return nil
		}
	}
	return errors.New("no such person")
}

func (m *memStore) PINFailures(_ context.Context, id ids.PersonID) (int, time.Time, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	f := m.failures[id]
	return f.n, f.until, nil
}

func (m *memStore) SetPINFailures(_ context.Context, id ids.PersonID, n int, until time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.failures == nil {
		m.failures = map[ids.PersonID]struct {
			n     int
			until time.Time
		}{}
	}
	m.failures[id] = struct {
		n     int
		until time.Time
	}{n, until}
	return nil
}

func (m *memStore) ClearPINFailures(_ context.Context, id ids.PersonID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.failures, id)
	return nil
}

func (m *memStore) Audit(_ context.Context, e AuditEvent) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.audits = append(m.audits, e)
	return nil
}

func (m *memStore) events() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]string, len(m.audits))
	for i, a := range m.audits {
		out[i] = a.Event
	}
	return out
}

// fastHash keeps tests quick; the real parameters are checked separately.
var fastHash = HashParams{Time: 1, Memory: 64, Threads: 1}

type peopleFixture struct {
	p     *People
	store *memStore
	now   *time.Time
	owner Person
}

// newPeople returns a People over a store holding one owner without a PIN,
// as Bootstrap leaves a new laptop.
func newPeople(t *testing.T) *peopleFixture {
	t.Helper()
	now := testutil.T0
	var n uint64 = 100
	owner := Person{ID: testutil.ID[ids.PersonID](1), StoreID: testutil.ID[ids.StoreID](1), Name: "Owner", Role: RoleOwner, Active: true, CreatedAt: now, UpdatedAt: now}
	store := &memStore{people: []StoredPerson{{Person: owner}}}
	p, err := NewPeople(store, PeopleConfig{
		Store: owner.StoreID, Device: testutil.ID[ids.DeviceID](1),
		Now:   func() time.Time { return now },
		NewID: func() ([16]byte, error) { n++; return testutil.ID[[16]byte](n), nil },
		Rand:  bytes.NewReader(bytes.Repeat([]byte{7}, 4096)),
		Hash:  fastHash,
	})
	if err != nil {
		t.Fatal(err)
	}
	return &peopleFixture{p: p, store: store, now: &now, owner: owner}
}

// setUp gives the owner PIN 2580 and returns them signed in as an actor.
func (f *peopleFixture) setUp(t *testing.T) Actor {
	t.Helper()
	if _, err := f.p.SetupOwner(context.Background(), "Suresh Patel", "2580", "2580"); err != nil {
		t.Fatal(err)
	}
	return Actor{Person: f.owner.ID, Role: RoleOwner}
}
