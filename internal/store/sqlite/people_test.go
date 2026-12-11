package sqlite

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
)

func auditEvent(n uint64, event string) auth.AuditEvent {
	return auth.AuditEvent{ID: testutil.ID[ids.AuditID](n), StoreID: storeA, At: testutil.T0.Add(time.Duration(n) * time.Second), Person: owner, Event: event, Detail: "d"}
}

func TestPeople_SaveAndReadBack(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, _ := openTemp(t)
	seed(t, db)
	p := auth.Person{ID: testutil.ID[ids.PersonID](7), StoreID: storeA, Name: "Raju", Role: auth.RoleHelper, Active: true, CreatedAt: testutil.T0, UpdatedAt: testutil.T0}
	hash := []byte("argon2id$v=19$m=64,t=1,p=1$c2FsdHNhbHQ$a2V5a2V5a2V5a2V5a2V5a2V5")
	if err := db.SavePerson(ctx, auth.PersonChange{Person: p, New: true, PINHash: hash, Op: opID(1), Device: devA, Audit: auditEvent(1, auth.EventPersonAdded)}); err != nil {
		t.Fatal(err)
	}
	p.Name, p.Role, p.Active = "Raju Bhai", auth.RoleOwner, false
	p.UpdatedAt = testutil.T0.Add(time.Hour)
	if err := db.SavePerson(ctx, auth.PersonChange{Person: p, Op: opID(2), Device: devA, Audit: auditEvent(2, auth.EventPersonChanged)}); err != nil {
		t.Fatal(err)
	}
	all, err := db.People(ctx, storeA)
	if err != nil {
		t.Fatal(err)
	}
	var got auth.StoredPerson
	for _, x := range all {
		if x.ID == p.ID {
			got = x
		}
	}
	if got.Name != "Raju Bhai" || got.Role != auth.RoleOwner || got.Active || !got.HasPIN || !bytes.Equal(got.PINHash, hash) || !got.UpdatedAt.Equal(p.UpdatedAt) {
		t.Fatalf("read back = %+v", got)
	}
	newHash := []byte("argon2id$new")
	if err := db.SavePerson(ctx, auth.PersonChange{Person: p, PINHash: newHash, Op: opID(3), Device: devA, Audit: auditEvent(3, auth.EventPINSet)}); err != nil {
		t.Fatal(err)
	}
	all, _ = db.People(ctx, storeA)
	for _, x := range all {
		if x.ID == p.ID && !bytes.Equal(x.PINHash, newHash) {
			t.Fatal("PIN not changed")
		}
	}
	// No outbox payload ever carries a PIN hash.
	rows, err := db.read.QueryContext(ctx, "SELECT payload FROM outbox WHERE entity = 'person'")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		var payload string
		if err := rows.Scan(&payload); err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(payload), &m); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(payload, "argon2id") || m["name"] == nil {
			t.Fatalf("payload = %s", payload)
		}
		n++
	}
	if err := rows.Err(); err != nil || n != 3 {
		t.Fatalf("person ops = %d, %v", n, err)
	}
	if count(t, db, "audit_log") != 3 {
		t.Fatal("audit rows")
	}
}

func TestPINFailures_RoundTrip(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, _ := openTemp(t)
	seed(t, db)
	if n, until, err := db.PINFailures(ctx, owner); err != nil || n != 0 || !until.IsZero() {
		t.Fatalf("none yet: %d %v %v", n, until, err)
	}
	if err := db.SetPINFailures(ctx, owner, 2, time.Time{}); err != nil {
		t.Fatal(err)
	}
	if n, until, _ := db.PINFailures(ctx, owner); n != 2 || !until.IsZero() {
		t.Fatalf("2 failures: %d %v", n, until)
	}
	lock := testutil.T0.Add(30 * time.Second)
	if err := db.SetPINFailures(ctx, owner, 5, lock); err != nil {
		t.Fatal(err)
	}
	if n, until, _ := db.PINFailures(ctx, owner); n != 5 || !until.Equal(lock) {
		t.Fatalf("locked: %d %v", n, until)
	}
	if err := db.ClearPINFailures(ctx, owner); err != nil {
		t.Fatal(err)
	}
	if n, _, _ := db.PINFailures(ctx, owner); n != 0 {
		t.Fatal("not cleared")
	}
	if err := db.SetPINFailures(ctx, testutil.ID[ids.PersonID](99), 1, time.Time{}); err == nil {
		t.Fatal("failures for an unknown person")
	}
}

func TestAuditLog_NewestFirstAndAppendOnly(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, _ := openTemp(t)
	seed(t, db)
	for i := uint64(1); i <= 3; i++ {
		if err := db.Audit(ctx, auditEvent(i, auth.EventPINFailed)); err != nil {
			t.Fatal(err)
		}
	}
	anon := auditEvent(4, auth.EventPINLocked)
	anon.Person = ids.PersonID{}
	if err := db.Audit(ctx, anon); err != nil {
		t.Fatal(err)
	}
	got, err := db.AuditLog(ctx, storeA, 3)
	if err != nil || len(got) != 3 || got[0].ID != anon.ID || !got[0].Person.IsZero() || got[1].Person != owner {
		t.Fatalf("AuditLog = %+v %v", got, err)
	}
	for _, q := range []string{"UPDATE audit_log SET detail = 'x'", "DELETE FROM audit_log"} {
		if _, err := db.write.ExecContext(ctx, q); err == nil || !strings.Contains(err.Error(), "append-only") {
			t.Errorf("%s: %v", q, err)
		}
	}
	if err := db.Audit(ctx, auth.AuditEvent{ID: testutil.ID[ids.AuditID](9), StoreID: storeA, At: testutil.T0, Event: ""}); err == nil {
		t.Fatal("empty event accepted")
	}
}

func TestAutoLockMinutes_DefaultAndBounds(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, _ := openTemp(t)
	if n, err := db.AutoLockMinutes(ctx); err != nil || n != 10 {
		t.Fatalf("default = %d %v", n, err)
	}
	if err := db.SetAutoLockMinutes(ctx, 30); err != nil {
		t.Fatal(err)
	}
	if n, _ := db.AutoLockMinutes(ctx); n != 30 {
		t.Fatalf("after set = %d", n)
	}
	for _, bad := range []int{0, 121} {
		if err := db.SetAutoLockMinutes(ctx, bad); err == nil {
			t.Errorf("%d accepted", bad)
		}
	}
}

func TestBackupTo_WritesAReadableCopy(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, path := openTemp(t)
	seed(t, db)
	if err := db.AppendEntry(ctx, newEntry(t, 1, custA, "udhaar", 11000), opID(1)); err != nil {
		t.Fatal(err)
	}
	out := path + ".backup"
	if err := db.BackupTo(ctx, out); err != nil {
		t.Fatal(err)
	}
	copyDB, err := Open(ctx, out)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := copyDB.Close(ctx); err != nil {
			t.Error(err)
		}
	}()
	if err := copyDB.IntegrityCheck(ctx); err != nil {
		t.Fatal(err)
	}
	if b, err := copyDB.Balance(ctx, storeA, custA); err != nil || b != 11000 {
		t.Fatalf("balance in backup = %d %v", b, err)
	}
	if err := db.BackupTo(ctx, out); err == nil {
		t.Fatal("overwrote an existing backup")
	}
}
