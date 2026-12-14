package auth

import (
	"bytes"
	"context"
	"sync"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
)

type failure struct {
	n     int
	until time.Time
}

// memStore is an in-memory Store.
type memStore struct {
	mu       sync.Mutex
	owner    Person
	login    *Login
	failures map[ids.PersonID]failure
	changes  []LoginChange
	audits   []AuditEvent
	err      error // returned by every call when set
	saveErr  error // returned by SaveLogin only
}

func (m *memStore) Owner(context.Context, ids.StoreID) (Person, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.err != nil {
		return Person{}, m.err
	}
	if m.owner.ID.IsZero() {
		return Person{}, ErrOwnerMissing
	}
	return m.owner, nil
}

func (m *memStore) OwnerLogin(context.Context) (Login, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.err != nil {
		return Login{}, m.err
	}
	if m.login == nil {
		return Login{}, ErrNotSetUp
	}
	return *m.login, nil
}

func (m *memStore) SaveLogin(_ context.Context, c LoginChange) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.err != nil {
		return m.err
	}
	if m.saveErr != nil {
		return m.saveErr
	}
	l := c.Login
	m.login = &l
	if c.Person != nil {
		m.owner = c.Person.Person
		if c.Person.Audit.Event != "" {
			m.audits = append(m.audits, c.Person.Audit)
		}
	}
	m.changes = append(m.changes, c)
	m.audits = append(m.audits, c.Audit)
	return nil
}

func (m *memStore) Failures(_ context.Context, id ids.PersonID) (int, time.Time, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.err != nil {
		return 0, time.Time{}, m.err
	}
	f := m.failures[id]
	return f.n, f.until, nil
}

func (m *memStore) SetFailures(_ context.Context, id ids.PersonID, n int, until time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.failures == nil {
		m.failures = map[ids.PersonID]failure{}
	}
	m.failures[id] = failure{n, until}
	return m.err
}

func (m *memStore) ClearFailures(_ context.Context, id ids.PersonID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.failures, id)
	return m.err
}

func (m *memStore) Audit(_ context.Context, e AuditEvent) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.err != nil {
		return m.err
	}
	m.audits = append(m.audits, e)
	return nil
}

func (m *memStore) events() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]string, len(m.audits))
	for i, e := range m.audits {
		out[i] = e.Event
	}
	return out
}

var (
	testStore  = testutil.ID[ids.StoreID](1)
	testDevice = testutil.ID[ids.DeviceID](1)
	testOwner  = testutil.ID[ids.PersonID](1)
)

// clock is a settable fake "now".
type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *clock) Add(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

// newAccess returns Access over a store holding an owner with no login.
func newAccess(t *testing.T) (*Access, *memStore, *clock) {
	t.Helper()
	st := &memStore{owner: Person{ID: testOwner, StoreID: testStore, Name: "Owner", Role: RoleOwner, Active: true, CreatedAt: testutil.T0, UpdatedAt: testutil.T0}}
	clk := &clock{t: testutil.T0}
	var n uint64 = 100
	a, err := NewAccess(st, Config{
		Store: testStore, Device: testDevice, Now: clk.Now,
		NewID: func() ([16]byte, error) { n++; return testutil.ID[[16]byte](n), nil },
		Rand:  bytes.NewReader(bytes.Repeat([]byte{7, 1, 9}, 10000)), Hash: fastHash,
	})
	if err != nil {
		t.Fatal(err)
	}
	return a, st, clk
}

const goodPassword = "Counter@2580"

// setUp creates the standard test login: "suresh" / goodPassword.
func setUp(t *testing.T, a *Access) Person {
	t.Helper()
	p, _, err := a.Setup(context.Background(), SetupInput{Name: "Suresh Patel", Login: "Suresh", Email: "suresh@example.com", Password: goodPassword, Confirm: goodPassword})
	if err != nil {
		t.Fatal(err)
	}
	return p
}
