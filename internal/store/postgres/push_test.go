package postgres_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/catalog"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/customers"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ledger"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/store/postgres"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/store/sqlite"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/sync"
)

// testURL is a throwaway Postgres database. These tests drop schema pks in
// it, so never point it at a real one.
func testURL(t *testing.T) string {
	t.Helper()
	url := os.Getenv("PKS_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("PKS_TEST_DATABASE_URL not set: no test Postgres")
	}
	return url
}

func freshSchema(t *testing.T, url string) {
	t.Helper()
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	if _, err := conn.Exec(ctx, "DROP SCHEMA IF EXISTS pks CASCADE"); err != nil {
		t.Fatal(err)
	}
}

// shop is a real laptop database with a little of everything in it.
type shop struct {
	db             *sqlite.DB
	path           string
	id             sqlite.Identity
	khata          *customers.Khata
	ramesh, sunita ids.CustomerID
}

func newShop(t *testing.T) *shop {
	t.Helper()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "shop.db")
	db, err := sqlite.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close(context.Background()) }) //nolint:errcheck // test cleanup
	id, err := db.Bootstrap(ctx, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	owner := auth.Actor{Person: id.Owner, Role: auth.RoleOwner}
	cat, err := catalog.Open(ctx, db, catalog.Config{Store: id.Store, Device: id.Device, Now: time.Now, NewID: ids.New[[16]byte]})
	if err != nil {
		t.Fatal(err)
	}
	top := must(cat.SaveCategory(ctx, owner, ids.CategoryID{}, catalog.CategoryInput{Name: "Grains", NameMr: "धान्य"}))(t)
	sub := must(cat.SaveCategory(ctx, owner, ids.CategoryID{}, catalog.CategoryInput{Parent: top.ID, Name: "Rice", NameMr: "तांदूळ"}))(t)
	p := must(cat.Save(ctx, owner, ids.ProductID{}, catalog.Input{
		Name: "Basmati Rice", NameMr: "बासमती तांदूळ", Brand: "India Gate", Size: "1 kg",
		Category: sub.ID.String(), Aliases: []string{"chawal"}, Selling: "120", MRP: "135",
	}))(t)
	must(cat.Save(ctx, owner, p.ID, catalog.Input{
		Name: "Basmati Rice", NameMr: "बासमती तांदूळ", Brand: "India Gate", Size: "1 kg",
		Category: sub.ID.String(), Aliases: []string{"chawal"}, Selling: "125", MRP: "135",
	}))(t)
	k, err := customers.Open(ctx, db, customers.Config{Store: id.Store, Device: id.Device, Now: time.Now, NewID: ids.New[[16]byte]})
	if err != nil {
		t.Fatal(err)
	}
	s := &shop{db: db, path: path, id: id, khata: k}
	s.ramesh = must(k.Add(ctx, owner, customers.Input{Name: "Ramesh Kumar", Phone: "9000000101", Note: "Gali 3"}))(t).ID
	s.sunita = must(k.Add(ctx, owner, customers.Input{Name: "Sunita Sharma"}))(t).ID
	must(k.AddOpening(ctx, owner, s.ramesh, ledger.Increase, "640", "from the paper book"))(t)
	u := must(k.AddEntry(ctx, owner, customers.EntryInput{Customer: s.ramesh, Kind: ledger.KindUdhaar, Amount: "90", Confirmed: true}))(t)
	must(k.AddEntry(ctx, owner, customers.EntryInput{Customer: s.ramesh, Kind: ledger.KindReceived, Amount: "50", Method: ledger.MethodUPI, Confirmed: true}))(t)
	must(k.AddEntry(ctx, owner, customers.EntryInput{Customer: s.sunita, Kind: ledger.KindUdhaar, Amount: "30.50", Confirmed: true}))(t)
	must(k.Reverse(ctx, owner, s.ramesh, u.Entry.ID, "typed the wrong amount"))(t)
	return s
}

func must[T any](v T, err error) func(*testing.T) T {
	return func(t *testing.T) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}

func identity(s *shop) postgres.Identity {
	return postgres.Identity{Store: s.id.Store, StoreName: "Patel Kirana Stores", Device: s.id.Device, DeviceName: "Counter laptop", Owner: s.id.Owner, OwnerName: s.id.OwnerName}
}

func count(t *testing.T, c *pgx.Conn, table string) int {
	t.Helper()
	var n int
	if err := c.QueryRow(context.Background(), "SELECT count(*) FROM pks."+table).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestPush_EverythingReachesTheCloudOnceWithTheSameBalances(t *testing.T) {
	url := testURL(t)
	freshSchema(t, url)
	ctx := context.Background()
	s := newShop(t)
	ops, err := s.db.Pending(ctx, sync.MaxBatch)
	if err != nil {
		t.Fatal(err)
	}

	cloud, err := postgres.Open(ctx, url, identity(s))
	if err != nil {
		t.Fatal(err)
	}
	defer cloud.Close()
	w := sync.NewWorker(s.db, func() sync.Cloud { return cloud }, time.Now, slog.New(slog.NewTextHandler(io.Discard, nil)))
	sent, err := w.Once(ctx)
	if err != nil || sent != len(ops) {
		t.Fatalf("Once = %d, %v; want %d ops sent", sent, err, len(ops))
	}
	if n, _ := s.db.PendingOps(ctx); n != 0 { //nolint:errcheck // checked by value
		t.Fatalf("pending after push = %d", n)
	}

	// The same batch again, as after a lost answer: nothing doubles.
	acks, err := cloud.Push(ctx, ops)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range acks {
		if a.Problem != "" {
			t.Fatalf("replay refused %s: %s", a.Entity, a.Problem)
		}
	}
	// Opening twice applies no migration twice.
	again, err := postgres.Open(ctx, url, identity(s))
	if err != nil {
		t.Fatal(err)
	}
	again.Close()

	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	want := map[string]int{"stores": 1, "devices": 1, "people": 1, "customers": 2, "categories": 2,
		"products": 1, "price_changes": 2, "ledger_entries": 5}
	for table, n := range want {
		if got := count(t, conn, table); got != n {
			t.Errorf("%s rows = %d, want %d", table, got, n)
		}
	}
	for _, c := range []ids.CustomerID{s.ramesh, s.sunita} {
		local, err := s.db.Balance(ctx, s.id.Store, c)
		if err != nil {
			t.Fatal(err)
		}
		var cloudBal int64
		if err := conn.QueryRow(ctx, "SELECT balance_paise FROM pks.customer_balances WHERE customer_id = $1", c.String()).Scan(&cloudBal); err != nil {
			t.Fatal(err)
		}
		if cloudBal != int64(local) {
			t.Errorf("customer %s: cloud balance %d, laptop %d", c, cloudBal, local)
		}
	}
	var method, aliases string
	if err := conn.QueryRow(ctx, "SELECT payment_method FROM pks.ledger_entries WHERE kind = 'received'").Scan(&method); err != nil || method != "upi" {
		t.Errorf("payment method = %q, %v", method, err)
	}
	if err := conn.QueryRow(ctx, "SELECT array_to_string(aliases, ',') || ' ' || selling_paise FROM pks.products").Scan(&aliases); err != nil || aliases != "chawal 12500" {
		t.Errorf("product = %q, %v", aliases, err)
	}
	if _, err := conn.Exec(ctx, "UPDATE pks.ledger_entries SET amount_paise = 1"); err == nil {
		t.Error("cloud khata accepted an UPDATE")
	}
	if _, err := conn.Exec(ctx, "DELETE FROM pks.ledger_entries"); err == nil {
		t.Error("cloud khata accepted a DELETE")
	}
	st := w.Status()
	if !st.Connected || st.Failing || st.LastSync.IsZero() {
		t.Errorf("status = %+v", st)
	}
}

func TestPush_RefusesAnotherStoresRowsAndBadDataButKeepsTheRest(t *testing.T) {
	url := testURL(t)
	freshSchema(t, url)
	ctx := context.Background()
	a, b := newShop(t), newShop(t)
	ops, err := a.db.Pending(ctx, sync.MaxBatch)
	if err != nil {
		t.Fatal(err)
	}
	ca, err := postgres.Open(ctx, url, identity(a))
	if err != nil {
		t.Fatal(err)
	}
	defer ca.Close()
	if _, err := ca.Push(ctx, ops); err != nil {
		t.Fatal(err)
	}
	cb, err := postgres.Open(ctx, url, identity(b))
	if err != nil {
		t.Fatal(err)
	}
	defer cb.Close()

	// Shop B replays shop A's changes: every one is refused, none written.
	acks, err := cb.Push(ctx, ops)
	if err != nil {
		t.Fatal(err)
	}
	for _, ack := range acks {
		if ack.Problem != postgres.ProblemOtherStore {
			t.Errorf("%s from another store: problem %q", ack.Entity, ack.Problem)
		}
	}

	// A zero amount is refused; the good op beside it still lands.
	bad := map[string]any{}
	var entry sync.PendingOp
	for _, op := range ops {
		if op.Entity == sync.EntityLedgerEntry {
			entry = op
		}
	}
	if err := json.Unmarshal(entry.Payload, &bad); err != nil {
		t.Fatal(err)
	}
	badID := must(ids.New[ids.EntryID]())(t)
	bad["id"], bad["amount_paise"], bad["kind"], bad["reverses_entry_id"] = badID.String(), 0, "udhaar", nil
	payload, _ := json.Marshal(bad) //nolint:errcheck // a plain map always marshals
	good, err := b.db.Pending(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	unknown := sync.PendingOp{ID: entry.ID, Entity: "invoice", EntityID: entry.EntityID, Payload: entry.Payload}
	acks, err = ca.Push(ctx, []sync.PendingOp{
		{ID: entry.ID, Entity: sync.EntityLedgerEntry, EntityID: badID.String(), Payload: payload},
		unknown,
	})
	if err != nil {
		t.Fatal(err)
	}
	if acks[0].Problem != postgres.ProblemInvalid+" (23514)" || acks[1].Problem != postgres.ProblemUnknown {
		t.Errorf("problems = %q, %q", acks[0].Problem, acks[1].Problem)
	}
	acks, err = cb.Push(ctx, good)
	if err != nil || acks[0].Problem != "" {
		t.Fatalf("shop B's own change: %v %q", err, acks[0].Problem)
	}

	// Refused rows stay pending on the laptop with their reason.
	if err := a.db.Acknowledge(ctx, []sync.Ack{{ID: ops[0].ID, Entity: ops[0].Entity, Problem: "not valid"}}, time.Now()); err != nil {
		t.Fatal(err)
	}
	if n, err := a.db.RefusedOps(ctx); err != nil || n != 1 {
		t.Errorf("refused = %d, %v", n, err)
	}
	first, err := a.db.Pending(ctx, len(ops))
	if err != nil || first[len(first)-1].ID != ops[0].ID {
		t.Errorf("refused row should sort last: %v", err)
	}
}

func TestOpen_FailsClearly(t *testing.T) {
	ctx := context.Background()
	if _, err := postgres.Open(ctx, "::not a url::", postgres.Identity{}); !errors.Is(err, postgres.ErrBadURL) {
		t.Errorf("bad url: %v", err)
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if _, err := postgres.Open(ctx, "postgres://nobody@127.0.0.1:1/none?connect_timeout=2", postgres.Identity{}); err == nil {
		t.Error("no server: want an error")
	}
}
