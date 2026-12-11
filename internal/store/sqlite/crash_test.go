package sqlite

import (
	"bufio"
	"context"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ledger"
)

// Crash test (AGENTS.md §12.2.3): a child process appends entries and
// prints "ack N" only after each commit returns; the parent kills it at a
// random moment. On reopen the file must pass integrity_check and contain
// every acknowledged entry. A process kill can't cut the power, so this
// proves the commit protocol and WAL recovery; synchronous=FULL (checked in
// TestOpen_AppliesPragmasToWriterAndReaders) covers the OS cache.

const (
	envCrashDB    = "PKS_CRASH_CHILD_DB"
	envCrashStart = "PKS_CRASH_CHILD_START"
	envCrashRound = "PKS_CRASH_ROUNDS"
)

// TestCrashChild is the child half; it does nothing in a normal test run.
func TestCrashChild(t *testing.T) {
	path := os.Getenv(envCrashDB)
	if path == "" {
		t.Skip("only runs as the crash test's child process")
	}
	start, err := strconv.ParseUint(os.Getenv(envCrashStart), 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	db, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	for n := start; ; n++ {
		if err := db.AppendEntry(ctx, newEntry(t, n, custA, ledger.KindUdhaar, 100), opID(n)); err != nil {
			t.Fatal(err)
		}
		if _, err := fmt.Fprintf(os.Stdout, "ack %d\n", n); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCrash_AcknowledgedEntriesSurviveKill(t *testing.T) {
	if testing.Short() {
		t.Skip("spawns processes")
	}
	rounds := 6
	if v, err := strconv.Atoi(os.Getenv(envCrashRound)); err == nil && v > 0 {
		rounds = v
	}
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "crash.db")
	db, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	seed(t, db)
	if err := db.Close(ctx); err != nil {
		t.Fatal(err)
	}

	rng := rand.New(rand.NewPCG(uint64(time.Now().UnixNano()), 1))
	acked := map[uint64]bool{}
	next := uint64(1)
	for round := 0; round < rounds; round++ {
		got := runAndKill(t, path, next, time.Duration(50+rng.IntN(400))*time.Millisecond)
		for _, n := range got {
			acked[n] = true
			next = max(next, n+1)
		}
		next += 10_000 // a write in flight at the kill may or may not have landed

		db, err := Open(ctx, path)
		if err != nil {
			t.Fatalf("round %d: reopen: %v", round, err)
		}
		if err := db.IntegrityCheck(ctx); err != nil {
			t.Fatalf("round %d: %v", round, err)
		}
		stored, err := db.Entries(ctx, storeA, custA)
		if err != nil {
			t.Fatalf("round %d: %v", round, err)
		}
		present := make(map[string]bool, len(stored))
		for _, e := range stored {
			present[e.ID.String()] = true
		}
		for n := range acked {
			if !present[entryID(n).String()] {
				t.Fatalf("round %d: acknowledged entry %d lost after kill", round, n)
			}
		}
		if err := db.Close(ctx); err != nil {
			t.Fatal(err)
		}
		t.Logf("round %d: %d acknowledged so far, %d stored", round, len(acked), len(stored))
	}
	if len(acked) == 0 {
		t.Fatal("child never acknowledged an entry")
	}
}

// runAndKill starts the child, lets it write for d, kills it, and returns
// the entry numbers it acknowledged.
func runAndKill(t *testing.T, path string, start uint64, d time.Duration) []uint64 {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestCrashChild$", "-test.count=1")
	cmd.Env = append(os.Environ(), envCrashDB+"="+path, envCrashStart+"="+strconv.FormatUint(start, 10))
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}

	var (
		mu    sync.Mutex
		acks  []uint64
		first = make(chan struct{})
		wg    sync.WaitGroup
	)
	wg.Add(1)
	go func() {
		defer wg.Done()
		sc := bufio.NewScanner(out)
		once := sync.Once{}
		for sc.Scan() {
			n, ok := strings.CutPrefix(sc.Text(), "ack ")
			if !ok {
				continue
			}
			v, err := strconv.ParseUint(n, 10, 64)
			if err != nil {
				continue
			}
			mu.Lock()
			acks = append(acks, v)
			mu.Unlock()
			once.Do(func() { close(first) })
		}
	}()

	select {
	case <-first:
	case <-time.After(30 * time.Second):
		t.Fatal("child wrote nothing within 30 s")
	}
	time.Sleep(d) // let it write for a random while; this is the point of the test
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	wg.Wait()
	_ = cmd.Wait() // the error is the kill we just caused
	mu.Lock()
	defer mu.Unlock()
	return acks
}
