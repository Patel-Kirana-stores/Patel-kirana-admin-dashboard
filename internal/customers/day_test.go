package customers

import (
	"slices"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ledger"
)

func TestDay_ReportsOneCalendarDayAndItsNewCustomers(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	ist := time.FixedZone("IST", 5*3600+1800)
	a := f.add(t, "Ramesh", "")
	f.entry(t, a.ID, ledger.KindUdhaar, "100")

	today, err := f.k.Day(bg, ist, 0)
	if err != nil || today.Given != rupees(100) || !slices.Equal(today.NewCustomers, []string{"Ramesh"}) {
		t.Fatalf("today = %+v %v", today, err)
	}
	if h, m, _ := today.Date.Clock(); h != 0 || m != 0 {
		t.Fatalf("day starts at midnight, got %v", today.Date)
	}
	yesterday, err := f.k.Day(bg, ist, 1)
	if err != nil || yesterday.Given != 0 || len(yesterday.NewCustomers) != 0 || !yesterday.Date.Equal(today.Date.AddDate(0, 0, -1)) {
		t.Fatalf("yesterday = %+v %v", yesterday, err)
	}
	if r, _ := f.k.Day(bg, ist, -3); !r.Date.Equal(today.Date) {
		t.Fatal("the future reads as today")
	}
	if r, _ := f.k.Day(bg, ist, 10_000); !r.Date.Equal(today.Date.AddDate(0, 0, -MaxDaysBack)) {
		t.Fatal("too far back is clamped")
	}
}
