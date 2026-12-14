package main

import (
	"strings"
	"testing"
)

func TestCompare(t *testing.T) {
	t.Parallel()
	base, err := parse(strings.NewReader(`
goos: windows
BenchmarkParse-4        1000000    100 ns/op    0 B/op
BenchmarkParse-4        1000000    110 ns/op    0 B/op
BenchmarkParse-4        1000000     90 ns/op    0 B/op
BenchmarkAppendEntry-4     1000   5000 ns/op
`))
	if err != nil {
		t.Fatal(err)
	}
	head, err := parse(strings.NewReader(`
BenchmarkParse-8        1000000    115 ns/op
BenchmarkAppendEntry-8     1000   7000 ns/op
BenchmarkNew-8             1000     10 ns/op
`))
	if err != nil {
		t.Fatal(err)
	}
	report, failed := compare(base, head)
	if !failed {
		t.Fatalf("40%% slower AppendEntry should fail:\n%s", report)
	}
	for _, want := range []string{"BenchmarkAppendEntry", "REGRESSED", "BenchmarkParse", "+15.0%  ok", "BenchmarkNew", "(new)"} {
		if !strings.Contains(report, want) {
			t.Errorf("report lacks %q:\n%s", want, report)
		}
	}
	if m := median([]float64{4, 1, 3, 2}); m != 2.5 {
		t.Fatalf("median = %v", m)
	}
}
