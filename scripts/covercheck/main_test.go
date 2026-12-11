package main

import (
	"strings"
	"testing"
)

func TestCheck(t *testing.T) {
	t.Parallel()
	in := strings.Join([]string{
		"ok  \tgithub.com/designnectar03-cmyk/patel-kirana-stores/internal/money\t0.1s\tcoverage: 100.0% of statements",
		"ok  \tgithub.com/designnectar03-cmyk/patel-kirana-stores/internal/ledger\t0.1s\tcoverage: 94.9% of statements",
		"?   \tgithub.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil\t[no test files]",
	}, "\n")
	floors := map[string]float64{"internal/money": 95, "internal/ledger": 95, "internal/sync": 95}
	failures, report, err := check(strings.NewReader(in), floors)
	if err != nil {
		t.Fatal(err)
	}
	if failures != 2 {
		t.Fatalf("failures = %d, want 2 (ledger below, sync missing)\n%s", failures, report)
	}
	for _, want := range []string{"internal/ledger", "BELOW FLOOR", "internal/sync", "MISSING", "internal/money"} {
		if !strings.Contains(report, want) {
			t.Errorf("report lacks %q:\n%s", want, report)
		}
	}
}
