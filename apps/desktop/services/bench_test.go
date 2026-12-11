package services

import (
	"fmt"
	"testing"
)

// The AGENTS.md §6.1 budgets for the khata, measured through the same
// service calls the UI makes, over a real SQLite file with synchronous=FULL:
// save an entry ≤ 20 ms, open a customer with 1,000 entries ≤ 50 ms.

func BenchmarkAddEntry(b *testing.B) {
	s := newShop(b)
	c := s.customer(b, "Ramesh Kumar")
	// Confirmed: the same ₹10 again and again is a duplicate by design; the
	// save still runs every check before it writes.
	form := EntryForm{CustomerID: c.Row.ID, Kind: "udhaar", Amount: "10", Confirmed: true}
	b.ResetTimer()
	for b.Loop() {
		if _, err := s.khata.AddEntry(ctx, form); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkCheck is the review step (and the live line under the amount)
// for a customer with 1,000 entries: it reads their book each time.
func BenchmarkCheck(b *testing.B) {
	s := newShop(b)
	c := s.customer(b, "Ramesh Kumar")
	for range 1000 {
		s.give(b, c.Row.ID, "udhaar", "10")
	}
	form := EntryForm{CustomerID: c.Row.ID, Kind: "udhaar", Amount: "1200"}
	b.ResetTimer()
	for b.Loop() {
		ck, err := s.khata.Check(ctx, form)
		if err != nil || len(ck.Warnings) == 0 {
			b.Fatal(ck.Warnings, err)
		}
	}
}

func BenchmarkCustomer1000(b *testing.B) {
	s := newShop(b)
	c := s.customer(b, "Ramesh Kumar")
	for i := range 1000 {
		kind := "udhaar"
		if i%4 == 3 {
			kind = "received"
		}
		s.give(b, c.Row.ID, kind, "10")
	}
	for _, lines := range []int{100, 1000} {
		b.Run(fmt.Sprintf("lines=%d", lines), func(b *testing.B) {
			for b.Loop() {
				d, err := s.khata.Customer(ctx, c.Row.ID, lines)
				if err != nil || d.TotalLines != 1000 {
					b.Fatal(d.TotalLines, err)
				}
			}
		})
	}
}

func BenchmarkOverview500(b *testing.B) {
	s := newShop(b)
	for i := range 500 {
		c := s.customer(b, fmt.Sprintf("Customer %03d", i))
		if i%2 == 0 {
			s.give(b, c.Row.ID, "udhaar", "120")
		}
	}
	for b.Loop() {
		o, err := s.khata.Overview(ctx, CustomerQuery{Filter: "dues", Sort: "amount"})
		if err != nil || len(o.Rows) != 250 {
			b.Fatal(len(o.Rows), err)
		}
	}
}
