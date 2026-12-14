package services

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	stdsync "sync"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/update"
)

type fakeReleases struct {
	mu        stdsync.Mutex
	m         update.Manifest
	newer     bool
	checkErr  error
	dlErr     error
	downloads int
}

func (f *fakeReleases) Check(context.Context) (update.Manifest, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.m, f.newer, f.checkErr
}

func (f *fakeReleases) Download(_ context.Context, _ update.Manifest, dst string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.downloads++
	if f.dlErr != nil {
		return f.dlErr
	}
	return os.WriteFile(dst, []byte("new build"), 0o600)
}

type updatesRig struct {
	svc      *Updates
	src      *fakeReleases
	exe      string
	restarts int
	logs     *bytes.Buffer
}

func newUpdatesRig(t *testing.T, s *Session) *updatesRig {
	t.Helper()
	r := &updatesRig{
		src:  &fakeReleases{m: update.Manifest{Version: "0.2.0", SHA256: "aa", Notes: "Restore from the cloud"}, newer: true},
		exe:  filepath.Join(t.TempDir(), "StoreManager.exe"),
		logs: &bytes.Buffer{},
	}
	if err := os.WriteFile(r.exe, []byte("running build"), 0o600); err != nil {
		t.Fatal(err)
	}
	r.svc = NewUpdates(r.src, r.exe, "0.1.0", s, func() { r.restarts++ }, func() time.Time { return testutil.T0 },
		slog.New(slog.NewJSONHandler(r.logs, nil)))
	return r
}

func TestUpdates_DownloadsThenRestartsIntoTheNewVersion(t *testing.T) {
	t.Parallel()
	r := newUpdatesRig(t, ownerSession())
	if v := r.svc.State(); !v.Enabled || v.Current != "0.1.0" || v.Ready || v.Latest != "" {
		t.Fatalf("State = %+v", v)
	}
	if w := wireOf(t, r.svc.RestartNow(ctx)); w.Code != CodeRule {
		t.Fatalf("restart with nothing ready: %+v", w)
	}
	v, err := r.svc.CheckNow(ctx)
	if err != nil || !v.Ready || v.Latest != "0.2.0" || v.Notes == "" || v.Checked == "" || v.Checking || v.Failed {
		t.Fatalf("CheckNow = %+v, %v", v, err)
	}
	if _, err := r.svc.CheckNow(ctx); err != nil || r.src.downloads != 1 {
		t.Fatalf("downloaded the same release again: %d, %v", r.src.downloads, err)
	}
	if err := r.svc.RestartNow(ctx); err != nil || r.restarts != 1 {
		t.Fatalf("RestartNow = %v, %d", err, r.restarts)
	}
	if b, _ := os.ReadFile(r.exe); string(b) != "new build" {
		t.Fatalf("exe = %q", b)
	}
	if r.svc.State().Ready {
		t.Fatal("still ready after installing")
	}
}

func TestUpdates_UpToDateAndFailures(t *testing.T) {
	t.Parallel()
	r := newUpdatesRig(t, ownerSession())
	r.src.newer = false
	r.src.m.Version = "0.1.0"
	if v, _ := r.svc.CheckNow(ctx); v.Ready || v.Latest != "0.1.0" || r.src.downloads != 0 {
		t.Fatalf("up to date: %+v", v)
	}
	r.src.checkErr = errors.New("dial tcp: offline")
	if v, _ := r.svc.CheckNow(ctx); !v.Failed || v.Checked == "" {
		t.Fatalf("offline: %+v", v)
	}
	r.src.checkErr = nil
	r.src.newer = true
	r.src.dlErr = update.ErrDownload
	if v, _ := r.svc.CheckNow(ctx); !v.Failed || v.Ready {
		t.Fatalf("bad download: %+v", v)
	}
	if !strings.Contains(r.logs.String(), `"level":"ERROR"`) {
		t.Fatal("a download that fails its check isn't logged as an error")
	}
	// The exe can't be replaced: the owner sees a storage problem.
	r.src.dlErr = nil
	if _, err := r.svc.CheckNow(ctx); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(r.exe); err != nil {
		t.Fatal(err)
	}
	if w := wireOf(t, r.svc.RestartNow(ctx)); w.Code != CodeStorageUnavailable || r.restarts != 0 {
		t.Fatalf("install failure: %+v", w)
	}
}

func TestUpdates_OwnerOnlyAndOff(t *testing.T) {
	t.Parallel()
	for name, s := range map[string]*Session{"locked": lockedSession(), "helper": helperSession()} {
		r := newUpdatesRig(t, s)
		if _, err := r.svc.CheckNow(ctx); err == nil {
			t.Errorf("%s: CheckNow allowed", name)
		}
		if err := r.svc.RestartNow(ctx); err == nil {
			t.Errorf("%s: RestartNow allowed", name)
		}
	}
	off := NewUpdates(nil, "x.exe", "0.1.0", ownerSession(), func() {}, time.Now, slog.New(slog.DiscardHandler))
	if v, err := off.CheckNow(ctx); err != nil || v.Enabled {
		t.Fatalf("off: %+v, %v", v, err)
	}
	off.Run(ctx, func(time.Duration) <-chan time.Time { t.Fatal("an off build waited"); return nil })
}

func TestUpdates_RunChecksLaterThenDaily(t *testing.T) {
	t.Parallel()
	r := newUpdatesRig(t, ownerSession())
	r.src.checkErr = errors.New("offline")
	ctx, cancel := context.WithCancel(context.Background())
	var waits []time.Duration
	tick := make(chan time.Time, 1)
	after := func(d time.Duration) <-chan time.Time {
		waits = append(waits, d)
		switch len(waits) {
		case 2:
			r.src.mu.Lock()
			r.src.checkErr = nil
			r.src.mu.Unlock()
		case 4:
			cancel()
			return make(chan time.Time)
		}
		tick <- testutil.T0
		return tick
	}
	r.svc.Run(ctx, after)
	want := []time.Duration{UpdateFirstCheck, UpdateRetry, UpdateEvery, UpdateEvery}
	if len(waits) != len(want) {
		t.Fatalf("waits = %v", waits)
	}
	for i := range want {
		if waits[i] != want[i] {
			t.Fatalf("waits = %v, want %v", waits, want)
		}
	}
}
