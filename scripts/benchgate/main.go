// Command benchgate fails when a benchmark got more than 20 % slower than
// on main (AGENTS.md §6.2). It compares the median ns/op of each benchmark
// in two `go test -bench` outputs; run each side with -count=6 or more.
//
//	go run ./scripts/benchgate base.txt head.txt
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"sort"
	"strconv"
)

// maxSlowdown is the allowed ratio of head to base median time.
const maxSlowdown = 1.20

var benchLine = regexp.MustCompile(`^(Benchmark\S+?)(?:-\d+)?\s+\d+\s+([0-9.]+) ns/op`)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: benchgate BASE HEAD")
		os.Exit(2)
	}
	base, err := parseFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "benchgate:", err)
		os.Exit(2)
	}
	head, err := parseFile(os.Args[2])
	if err != nil {
		fmt.Fprintln(os.Stderr, "benchgate:", err)
		os.Exit(2)
	}
	report, failed := compare(base, head)
	fmt.Print(report)
	if failed {
		os.Exit(1)
	}
}

func parseFile(path string) (map[string][]float64, error) {
	f, err := os.Open(path) //nolint:gosec // CI passes its own result files
	if err != nil {
		return nil, err
	}
	defer f.Close() //nolint:errcheck // read-only file
	return parse(f)
}

// parse collects ns/op samples per benchmark name (GOMAXPROCS suffix dropped).
func parse(r io.Reader) (map[string][]float64, error) {
	out := map[string][]float64{}
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		m := benchLine.FindStringSubmatch(sc.Text())
		if m == nil {
			continue
		}
		v, err := strconv.ParseFloat(m[2], 64)
		if err != nil {
			return nil, err
		}
		out[m[1]] = append(out[m[1]], v)
	}
	return out, sc.Err()
}

func median(xs []float64) float64 {
	s := slices.Clone(xs)
	sort.Float64s(s)
	n := len(s)
	if n%2 == 1 {
		return s[n/2]
	}
	return (s[n/2-1] + s[n/2]) / 2
}

// compare reports every benchmark present on both sides; new benchmarks
// (only in head) are listed but can't regress.
func compare(base, head map[string][]float64) (string, bool) {
	names := make([]string, 0, len(head))
	for n := range head {
		names = append(names, n)
	}
	sort.Strings(names)
	var out []byte
	failed := false
	for _, n := range names {
		h := median(head[n])
		b, ok := base[n]
		if !ok {
			out = fmt.Appendf(out, "%-40s %12.0f ns/op  (new)\n", n, h)
			continue
		}
		ratio := h / median(b)
		status := "ok"
		if ratio > maxSlowdown {
			status, failed = "REGRESSED", true
		}
		out = fmt.Appendf(out, "%-40s %12.0f → %12.0f ns/op  %+6.1f%%  %s\n", n, median(b), h, (ratio-1)*100, status)
	}
	return string(out), failed
}
