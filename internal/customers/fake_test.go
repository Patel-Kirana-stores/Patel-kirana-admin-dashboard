package customers

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ledger"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/money"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
)

// memStore is an in-memory Store.
type memStore struct {
	mu        sync.Mutex
	customers []Customer
	entries   []ledger.Record
	changes   []Change
	audits    []auth.AuditEvent
	ops       []ids.OpID
	err       error
}

func (m *memStore) Customers(context.Context, ids.StoreID) ([]Customer, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.customers), m.err
}

func (m *memStore) Flows(context.Context, ids.StoreID) ([]Flow, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Flow, len(m.entries))
	for i, e := range m.entries {
		out[i] = Flow{Customer: e.CustomerID, Kind: e.Kind, Signed: e.Signed(), At: e.CreatedAt}
	}
	return out, m.err
}

func (m *memStore) SaveCustomer(_ context.Context, c Change) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.err != nil {
		return m.err
	}
	m.changes = append(m.changes, c)
	for i := range m.customers {
		if m.customers[i].ID == c.Customer.ID {
			m.customers[i] = c.Customer
			return nil
		}
	}
	m.customers = append(m.customers, c.Customer)
	return nil
}

func (m *memStore) Entries(_ context.Context, _ ids.StoreID, c ids.CustomerID) ([]ledger.Record, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []ledger.Record
	for _, e := range m.entries {
		if e.CustomerID == c {
			out = append(out, e)
		}
	}
	return out, m.err
}

func (m *memStore) AppendEntryAudited(_ context.Context, e ledger.Entry, op ids.OpID, a *auth.AuditEvent) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.err != nil {
		return m.err
	}
	m.entries = append(m.entries, ledger.Record{Entry: e})
	m.ops = append(m.ops, op)
	if a != nil {
		m.audits = append(m.audits, *a)
	}
	return nil
}

func (m *memStore) DayTotals(_ context.Context, _ ids.StoreID, from, to time.Time) (DayTotals, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	reversed := map[ids.EntryID]bool{}
	for _, e := range m.entries {
		if e.Kind == ledger.KindReversal {
			reversed[e.ReversesEntryID] = true
		}
	}
	var t DayTotals
	for _, e := range m.entries {
		if reversed[e.ID] || e.CreatedAt.Before(from) || !e.CreatedAt.Before(to) {
			continue
		}
		switch e.Kind {
		case ledger.KindUdhaar:
			t.Given += e.Amount
			t.GivenEntries++
		case ledger.KindReceived:
			switch e.Method {
			case ledger.MethodCash:
				t.ReceivedCash += e.Amount
			case ledger.MethodUPI:
				t.ReceivedUPI += e.Amount
			}
			t.Received += e.Amount
			t.ReceivedEntries++
		}
	}
	return t, m.err
}

var (
	bg      = context.Background()
	storeA  = testutil.ID[ids.StoreID](1)
	owner   = auth.Actor{Person: testutil.ID[ids.PersonID](1), Role: auth.RoleOwner}
	helper  = auth.Actor{Person: testutil.ID[ids.PersonID](2), Role: auth.RoleHelper}
	errDisk = errors.New("disk I/O error")
)

type fixture struct {
	k     *Khata
	store *memStore
	now   *time.Time
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	return openOn(t, &memStore{})
}

func openOn(t *testing.T, store *memStore) *fixture {
	t.Helper()
	now := testutil.T0
	var n uint64 = 1000
	var mu sync.Mutex
	k, err := Open(bg, store, Config{
		Store: storeA, Device: testutil.ID[ids.DeviceID](1),
		Now: func() time.Time { return now },
		NewID: func() ([16]byte, error) {
			mu.Lock()
			defer mu.Unlock()
			n++
			return testutil.ID[[16]byte](n), nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return &fixture{k: k, store: store, now: &now}
}

func (f *fixture) add(t *testing.T, name, phone string) Row {
	t.Helper()
	// ConfirmSimilar: some tests add namesakes on purpose; similar_test.go
	// covers the refusal.
	r, err := f.k.Add(bg, owner, Input{Name: name, Phone: phone, Note: "test", ConfirmSimilar: true})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func (f *fixture) entry(t *testing.T, c ids.CustomerID, k ledger.Kind, amount string) Saved {
	t.Helper()
	// Confirmed: these tests build histories; check_test.go covers warnings.
	s, err := f.k.AddEntry(bg, helper, EntryInput{Customer: c, Kind: k, Method: ledger.MethodCash, Amount: amount, Confirmed: true})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func rupees(n int64) money.Paise { return money.Paise(n * 100) }
