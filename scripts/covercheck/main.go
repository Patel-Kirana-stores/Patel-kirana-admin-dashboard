// Command covercheck enforces the per-package coverage floors from
// AGENTS.md §12.1. It reads `go test -cover ./...` output on stdin and fails
// if a package with a floor is below it or reports no coverage at all.
//
//	go test -race -cover ./... | go run ./scripts/covercheck
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
	"strconv"
)

const module = "github.com/designnectar03-cmyk/patel-kirana-stores/"

// floors maps package path (relative to the module) to its minimum
// statement coverage. Generated code (sqlitedb), test helpers (testutil),
// wiring (apps/desktop main) and dev scripts have no floor.
var floors = map[string]float64{
	"internal/money":        95,
	"internal/ledger":       95,
	"internal/sync":         95,
	"internal/auth":         85,
	"internal/backup":       85,
	"internal/catalog":      85,
	"internal/customers":    85,
	"internal/field":        85,
	"internal/ids":          85,
	"internal/logfile":      85,
	"internal/store/sqlite": 85,
	"internal/restore":      85,
	"internal/update":       85,
	"internal/whatsapp":     85,
	"apps/desktop/services": 80,
}

var line = regexp.MustCompile(`^ok\s+(\S+)\s+.*coverage: ([0-9.]+)% of statements`)

func main() {
	failures, report, err := check(os.Stdin, floors)
	if err != nil {
		fmt.Fprintln(os.Stderr, "covercheck:", err)
		os.Exit(2)
	}
	fmt.Print(report)
	if failures > 0 {
		os.Exit(1)
	}
}

// check parses go test output and returns the number of failing packages
// and a human-readable report.
func check(r io.Reader, floors map[string]float64) (int, string, error) {
	got := map[string]float64{}
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		m := line.FindStringSubmatch(sc.Text())
		if m == nil {
			continue
		}
		pct, err := strconv.ParseFloat(m[2], 64)
		if err != nil {
			return 0, "", fmt.Errorf("bad coverage %q: %w", m[2], err)
		}
		pkg := m[1]
		if len(pkg) > len(module) && pkg[:len(module)] == module {
			pkg = pkg[len(module):]
		}
		got[pkg] = pct
	}
	if err := sc.Err(); err != nil {
		return 0, "", err
	}
	names := make([]string, 0, len(floors))
	for p := range floors {
		names = append(names, p)
	}
	sort.Strings(names)
	failures := 0
	var out []byte
	for _, p := range names {
		pct, ok := got[p]
		status := "ok"
		switch {
		case !ok:
			status, failures = "MISSING", failures+1
		case pct < floors[p]:
			status, failures = "BELOW FLOOR", failures+1
		}
		out = fmt.Appendf(out, "%-26s %6.1f%%  floor %3.0f%%  %s\n", p, pct, floors[p], status)
	}
	return failures, string(out), nil
}
