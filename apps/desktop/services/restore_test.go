package services

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ledger"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/restore"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/store/postgres"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/sync"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
)

const cloudURL = "postgresql://shop:secret@db.example.com:5432/postgres" //nolint:gosec // a made-up address for tests

type fakeRestoreCloud struct {
	shops []postgres.CloudShop
	snap  sync.Snapshot
	err   error
}

func (f *fakeRestoreCloud) ListShops(context.Context, string) ([]postgres.CloudShop, error) {
	return f.shops, f.err
}

func (f *fakeRestoreCloud) ReadSnapshot(context.Context, string, ids.StoreID) (sync.Snapshot, error) {
	return f.snap, f.err
}

type fakeFresh struct {
	fresh bool
	err   error
}

func (f fakeFresh) Fresh(context.Context) (bool, error) { return f.fresh, f.err }

type restoreSecret struct {
	v   string
	err error
}

func (m *restoreSecret) Get() (string, error) { return m.v, nil }
func (m *restoreSecret) Set(s string) error {
	if m.err != nil {
		return m.err
	}
	m.v = s
	return nil
}
func (m *restoreSecret) Delete() error { m.v = ""; return nil }

type restoreRig struct {
	svc      *Restore
	cloud    *fakeRestoreCloud
	secret   *restoreSecret
	restarts int
	logs     *bytes.Buffer
	paths    restore.Paths
}

func cloudShopSnapshot() sync.Snapshot {
	const at = "2026-12-01T10:00:00.000000000Z"
	store, owner, cust := testutil.ID[ids.StoreID](1), testutil.ID[ids.PersonID](2), testutil.ID[ids.CustomerID](3)
	return sync.Snapshot{
		Store:     sync.StoreRow{ID: store, Name: "Patel Kirana Stores", CreatedAt: at},
		People:    []sync.PersonPayload{{ID: owner, StoreID: store, Name: "Suresh", Role: auth.RoleOwner, Active: true, CreatedAt: at, UpdatedAt: at}},
		Customers: []sync.CustomerPayload{{ID: cust, StoreID: store, Name: "Ramesh", Active: true, CreatedAt: at, UpdatedAt: at}},
		Entries: []sync.EntryRow{{
			LedgerEntryPayload: sync.LedgerEntryPayload{
				ID: testutil.ID[ids.EntryID](4), StoreID: store, CustomerID: cust, Kind: ledger.KindUdhaar, Direction: 1,
				AmountPaise: 123400, CreatedAt: at, CreatedBy: owner, DeviceID: testutil.ID[ids.DeviceID](5),
			},
			Seq: 1, ReceivedAt: at,
		}},
	}
}

func newRestoreRig(t *testing.T, local RestoreLocal) *restoreRig {
	t.Helper()
	r := &restoreRig{
		cloud:  &fakeRestoreCloud{snap: cloudShopSnapshot()},
		secret: &restoreSecret{},
		logs:   &bytes.Buffer{},
		paths:  restore.PathsFor(filepath.Join(t.TempDir(), "data", "store.db")),
	}
	r.svc = NewRestore(RestoreConfig{
		Cloud: r.cloud, Local: local, Paths: r.paths, Device: testutil.ID[ids.DeviceID](9), Secrets: r.secret,
		Restart: func() { r.restarts++ }, Now: func() time.Time { return testutil.T0 },
		Log: slog.New(slog.NewJSONHandler(r.logs, nil)),
	})
	return r
}

func TestRestore_FindsTheShopRestoresAndRestarts(t *testing.T) {
	t.Parallel()
	r := newRestoreRig(t, fakeFresh{fresh: true})
	st, err := r.svc.State(ctx)
	if err != nil || !st.CanRestore || st.Pending {
		t.Fatalf("State = %+v, %v", st, err)
	}
	r.cloud.shops = []postgres.CloudShop{{ID: testutil.ID[ids.StoreID](1), Name: "Patel Kirana Stores", Customers: 1, Entries: 1, LastEntry: testutil.T0}}
	shops, err := r.svc.Shops(ctx, "  "+cloudURL+"\n")
	if err != nil || len(shops) != 1 || shops[0].Name != "Patel Kirana Stores" || shops[0].LastEntry == "" {
		t.Fatalf("Shops = %+v, %v", shops, err)
	}
	if w := wireOf(t, r.svc.Restart(ctx)); w.Code != CodeRule {
		t.Fatalf("restart before a restore: %+v", w)
	}
	res, err := r.svc.Run(ctx, cloudURL, shops[0].ID)
	if err != nil || res.Customers != 1 || res.Entries != 1 || res.Balance != "₹1,234" {
		t.Fatalf("Run = %+v, %v", res, err)
	}
	if r.secret.v != cloudURL {
		t.Fatal("connection string not kept for syncing")
	}
	st, _ = r.svc.State(ctx)
	if st.CanRestore || !st.Pending {
		t.Fatalf("State after = %+v", st)
	}
	if w := wireOf(t, func() error { _, err := r.svc.Run(ctx, cloudURL, shops[0].ID); return err }()); w.Rule != RuleRestorePending {
		t.Fatalf("second run: %+v", w)
	}
	if err := r.svc.Restart(ctx); err != nil || r.restarts != 1 {
		t.Fatalf("Restart = %v, %d restarts", err, r.restarts)
	}
	if strings.Contains(r.logs.String(), "secret") {
		t.Fatal("log holds the connection string")
	}
}

func TestRestore_Refusals(t *testing.T) {
	t.Parallel()
	used := newRestoreRig(t, fakeFresh{fresh: false})
	if w := wireOf(t, func() error { _, err := used.svc.Shops(ctx, cloudURL); return err }()); w.Rule != RuleNotFresh {
		t.Fatalf("shop in use: %+v", w)
	}
	broken := newRestoreRig(t, fakeFresh{err: errors.New("disk")})
	if w := wireOf(t, func() error { _, err := broken.svc.State(ctx); return err }()); w.Code != CodeStorageUnavailable {
		t.Fatalf("local error: %+v", w)
	}
	if w := wireOf(t, func() error { _, err := broken.svc.Shops(ctx, cloudURL); return err }()); w.Code != CodeStorageUnavailable {
		t.Fatalf("local error on Shops: %+v", w)
	}

	r := newRestoreRig(t, fakeFresh{fresh: true})
	if w := wireOf(t, func() error { _, err := r.svc.Shops(ctx, "mysql://x"); return err }()); w.Code != CodeValidation || w.Fields[0].Field != "url" {
		t.Fatalf("bad url: %+v", w)
	}
	if w := wireOf(t, func() error { _, err := r.svc.Run(ctx, cloudURL, "not-an-id"); return err }()); w.Code != CodeValidation || w.Fields[0].Field != "store" {
		t.Fatalf("bad id: %+v", w)
	}
	cases := []struct {
		err  error
		code Code
		rule string
	}{
		{postgres.ErrBadURL, CodeValidation, ""},
		{postgres.ErrNoCloudCopy, CodeRule, RuleCloudEmpty},
		{sync.ErrSnapshot, CodeRule, RuleCloudBroken},
		{errors.New("dial tcp: no route to db.example.com"), CodeRule, RuleCloudUnreachable},
	}
	for _, c := range cases {
		r.cloud.err = c.err
		w := wireOf(t, func() error { _, err := r.svc.Shops(ctx, cloudURL); return err }())
		if w.Code != c.code || w.Rule != c.rule {
			t.Errorf("%v: %+v", c.err, w)
		}
	}
	if strings.Contains(r.logs.String(), "secret@") {
		t.Fatal("log holds the connection string")
	}
}

func TestRestore_RunFailures(t *testing.T) {
	t.Parallel()
	id := testutil.ID[ids.StoreID](1).String()
	r := newRestoreRig(t, fakeFresh{fresh: true})
	r.cloud.snap.Customers[0].Name = "" // refused by the laptop's own checks
	if w := wireOf(t, func() error { _, err := r.svc.Run(ctx, cloudURL, id); return err }()); w.Code != CodeStorageUnavailable {
		t.Fatalf("local write failure: %+v", w)
	}
	r = newRestoreRig(t, fakeFresh{fresh: true})
	r.cloud.snap.Entries[0].AmountPaise = 0
	if w := wireOf(t, func() error { _, err := r.svc.Run(ctx, cloudURL, id); return err }()); w.Rule != RuleCloudBroken {
		t.Fatalf("broken copy: %+v", w)
	}
	r = newRestoreRig(t, fakeFresh{fresh: true})
	r.secret.err = errors.New("credential manager locked")
	if w := wireOf(t, func() error { _, err := r.svc.Run(ctx, cloudURL, id); return err }()); w.Code != CodeStorageUnavailable {
		t.Fatalf("secret failure: %+v", w)
	}
}
