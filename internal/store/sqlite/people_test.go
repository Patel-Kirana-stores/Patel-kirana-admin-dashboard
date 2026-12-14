package sqlite

import (
	"bytes"
	"context"
	"errors"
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

func TestOwner_FindsFirstActiveOwner(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, _ := openTemp(t)
	if _, err := db.Owner(ctx, storeA); !errors.Is(err, auth.ErrOwnerMissing) {
		t.Fatalf("empty db: %v", err)
	}
	seed(t, db)
	p, err := db.Owner(ctx, storeA)
	if err != nil || p.ID != owner || p.Role != auth.RoleOwner || !p.Active || !p.CreatedAt.Equal(testutil.T0) {
		t.Fatalf("Owner = %+v, %v", p, err)
	}
}

func TestSaveLogin_RoundTripRenameAndNoHashInOutbox(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, _ := openTemp(t)
	seed(t, db)
	if _, err := db.OwnerLogin(ctx); !errors.Is(err, auth.ErrNotSetUp) {
		t.Fatalf("before setup: %v", err)
	}
	hash := []byte("argon2id$v=19$m=64,t=1,p=1$c2FsdHNhbHQ$a2V5a2V5a2V5a2V5a2V5a2V5")
	l := auth.Login{Person: owner, Login: "suresh", Email: "s@example.com", PasswordHash: hash, CreatedAt: testutil.T0, UpdatedAt: testutil.T0}
	renamed := auth.Person{ID: owner, StoreID: storeA, Name: "Suresh Patel", Role: auth.RoleOwner, Active: true, CreatedAt: testutil.T0, UpdatedAt: testutil.T0.Add(time.Minute)}
	c := auth.LoginChange{Login: l, New: true, Person: &auth.PersonChange{Person: renamed, Op: opID(1), Device: devA, Audit: auditEvent(1, auth.EventAccountChanged)}, Audit: auditEvent(2, auth.EventSetUp)}
	if err := db.SaveLogin(ctx, c); err != nil {
		t.Fatal(err)
	}
	got, err := db.OwnerLogin(ctx)
	if err != nil || got.Login != "suresh" || got.Email != "s@example.com" || !bytes.Equal(got.PasswordHash, hash) || got.Person != owner {
		t.Fatalf("OwnerLogin = %+v, %v", got, err)
	}
	if p, _ := db.Owner(ctx, storeA); p.Name != "Suresh Patel" {
		t.Fatalf("owner not renamed: %+v", p)
	}
	l.Login, l.UpdatedAt = "suresh2", testutil.T0.Add(time.Hour)
	if err := db.SaveLogin(ctx, auth.LoginChange{Login: l, Audit: auditEvent(3, auth.EventAccountChanged)}); err != nil {
		t.Fatal(err)
	}
	if got, _ := db.OwnerLogin(ctx); got.Login != "suresh2" || !got.CreatedAt.Equal(testutil.T0) {
		t.Fatalf("after update = %+v", got)
	}
	var payload string
	if err := db.read.QueryRowContext(ctx, "SELECT payload FROM outbox WHERE entity = 'person'").Scan(&payload); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(payload, "argon2id") || strings.Contains(payload, "suresh2") || !strings.Contains(payload, "Suresh Patel") {
		t.Fatalf("payload = %s", payload)
	}
	if count(t, db, "outbox") != 1 || count(t, db, "audit_log") != 3 {
		t.Fatal("outbox or audit rows")
	}
	quiet := renamed
	quiet.Name = "Suresh P"
	if err := db.SaveLogin(ctx, auth.LoginChange{Login: l, Person: &auth.PersonChange{Person: quiet, Op: opID(5), Device: devA}, Audit: auditEvent(5, auth.EventAccountChanged)}); err != nil {
		t.Fatal(err)
	}
	if count(t, db, "outbox") != 2 || count(t, db, "audit_log") != 4 {
		t.Fatal("an unaudited rename still wrote an audit row, or no outbox op")
	}
	bad := l
	bad.Login = "UPPER"
	if err := db.SaveLogin(ctx, auth.LoginChange{Login: bad, Audit: auditEvent(4, "x")}); err == nil {
		t.Fatal("upper-case login accepted by the database")
	}
}

func TestSession_SaveLoadClear(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, _ := openTemp(t)
	seed(t, db)
	if _, ok, err := db.LoadSession(ctx); ok || err != nil {
		t.Fatalf("empty: %v %v", ok, err)
	}
	s := SessionRecord{Person: owner, Started: testutil.T0, LastUsed: testutil.T0.Add(time.Hour)}
	if err := db.SaveSession(ctx, s); err != nil {
		t.Fatal(err)
	}
	s.LastUsed = testutil.T0.Add(2 * time.Hour)
	if err := db.SaveSession(ctx, s); err != nil {
		t.Fatal(err)
	}
	got, ok, err := db.LoadSession(ctx)
	if err != nil || !ok || got.Person != owner || !got.Started.Equal(s.Started) || !got.LastUsed.Equal(s.LastUsed) {
		t.Fatalf("LoadSession = %+v %v %v", got, ok, err)
	}
	if err := db.ClearSession(ctx); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := db.LoadSession(ctx); ok {
		t.Fatal("session survived ClearSession")
	}
}

func TestFailures_RoundTrip(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, _ := openTemp(t)
	seed(t, db)
	if n, until, err := db.Failures(ctx, owner); err != nil || n != 0 || !until.IsZero() {
		t.Fatalf("empty = %d %v %v", n, until, err)
	}
	if err := db.SetFailures(ctx, owner, 2, time.Time{}); err != nil {
		t.Fatal(err)
	}
	if n, until, _ := db.Failures(ctx, owner); n != 2 || !until.IsZero() {
		t.Fatalf("after 2 = %d %v", n, until)
	}
	lock := testutil.T0.Add(time.Minute)
	if err := db.SetFailures(ctx, owner, 5, lock); err != nil {
		t.Fatal(err)
	}
	if n, until, _ := db.Failures(ctx, owner); n != 5 || !until.Equal(lock) {
		t.Fatalf("after lock = %d %v", n, until)
	}
	if err := db.ClearFailures(ctx, owner); err != nil {
		t.Fatal(err)
	}
	if n, _, _ := db.Failures(ctx, owner); n != 0 {
		t.Fatal("not cleared")
	}
	if err := db.SetFailures(ctx, testutil.ID[ids.PersonID](99), 1, time.Time{}); err == nil {
		t.Fatal("unknown person accepted")
	}
}

func TestAuditLog_NewestFirstAndAppendOnly(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, _ := openTemp(t)
	seed(t, db)
	for i := uint64(1); i <= 3; i++ {
		if err := db.Audit(ctx, auditEvent(i, auth.EventSignInFailed)); err != nil {
			t.Fatal(err)
		}
	}
	anon := auditEvent(4, auth.EventSignInLocked)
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

func TestSaveLogin_KeepsTheRecoveryKey(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, _ := openTemp(t)
	seed(t, db)
	hash := []byte("argon2id$v=19$m=64,t=1,p=1$c2FsdHNhbHQ$a2V5a2V5a2V5a2V5a2V5a2V5")
	l := auth.Login{Person: owner, Login: "suresh", PasswordHash: hash, CreatedAt: testutil.T0, UpdatedAt: testutil.T0}
	if err := db.SaveLogin(ctx, auth.LoginChange{Login: l, Audit: auditEvent(1, auth.EventSetUp)}); err != nil {
		t.Fatal(err)
	}
	if got, err := db.OwnerLogin(ctx); err != nil || got.RecoveryHash != nil || !got.RecoveryAt.IsZero() {
		t.Fatalf("no key yet: %+v, %v", got, err)
	}
	l.RecoveryHash, l.RecoveryAt = []byte("argon2id$v=19$m=64,t=1,p=1$a2V5c2FsdA$cmVjb3ZlcnlyZWNvdmVyeQ"), testutil.T0.Add(time.Hour)
	if err := db.SaveLogin(ctx, auth.LoginChange{Login: l, Audit: auditEvent(2, auth.EventRecoveryKeyMade)}); err != nil {
		t.Fatal(err)
	}
	got, err := db.OwnerLogin(ctx)
	if err != nil || !bytes.Equal(got.RecoveryHash, l.RecoveryHash) || !got.RecoveryAt.Equal(l.RecoveryAt) {
		t.Fatalf("with key: %+v, %v", got, err)
	}
}
