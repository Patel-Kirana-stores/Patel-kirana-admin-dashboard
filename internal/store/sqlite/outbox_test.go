package sqlite

import (
	"context"
	"testing"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/customers"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ledger"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/sync"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
)

func TestOutbox_AcknowledgeMarksSentAndKeepsRefusedRowsLast(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, _ := openTemp(t)
	seed(t, db)
	now := testutil.T0
	k := openKhata(t, db, &now)
	ownerA := auth.Actor{Person: owner, Role: auth.RoleOwner}
	c, err := k.Add(ctx, ownerA, customers.Input{Name: "Mohan"})
	if err != nil {
		t.Fatal(err)
	}
	for _, amt := range []string{"10", "20"} {
		if _, err := k.AddEntry(ctx, ownerA, customers.EntryInput{Customer: c.ID, Kind: ledger.KindUdhaar, Amount: amt, Confirmed: true}); err != nil {
			t.Fatal(err)
		}
	}
	ops, err := db.Pending(ctx, sync.MaxBatch)
	if err != nil || len(ops) < 2 {
		t.Fatalf("pending = %d, %v", len(ops), err)
	}
	acks := make([]sync.Ack, len(ops))
	entries := 0
	for i, op := range ops {
		acks[i] = sync.Ack{ID: op.ID, Entity: op.Entity, EntityID: op.EntityID, Seq: int64(i + 1), ReceivedAt: testutil.T0}
		if op.Entity == sync.EntityLedgerEntry {
			entries++
		}
	}
	acks[0].Problem = "not valid"
	for range 2 { // a repeated answer changes nothing
		if err := db.Acknowledge(ctx, acks, testutil.T0); err != nil {
			t.Fatal(err)
		}
	}
	if n, err := db.PendingOps(ctx); err != nil || n != 1 {
		t.Errorf("pending = %d, %v", n, err)
	}
	if n, err := db.RefusedOps(ctx); err != nil || n != 1 {
		t.Errorf("refused = %d, %v", n, err)
	}
	left, err := db.Pending(ctx, sync.MaxBatch)
	if err != nil || len(left) != 1 || left[0].ID != ops[0].ID {
		t.Errorf("left = %v, %v", left, err)
	}
	var synced int
	if err := db.read.QueryRowContext(ctx, "SELECT count(*) FROM ledger_entry_sync").Scan(&synced); err != nil {
		t.Fatal(err)
	}
	want := entries
	if ops[0].Entity == sync.EntityLedgerEntry {
		want--
	}
	if synced != want {
		t.Errorf("entries marked as in the cloud = %d, want %d", synced, want)
	}
}
