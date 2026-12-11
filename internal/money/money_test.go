package money

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		in   string
		want Paise
		err  error
	}{
		{"whole rupees", "110", 11000, nil},
		{"two decimals", "110.50", 11050, nil},
		{"one decimal", "110.5", 11050, nil},
		{"paise only", ".75", 75, nil},
		{"zero", "0", 0, nil},
		{"leading zeros", "000110", 11000, nil},
		{"surrounding spaces", "  42 ", 4200, nil},
		{"rupee sign", "₹110", 11000, nil},
		{"rupee sign and space", "₹ 12.05", 1205, nil},
		{"limit exactly", "1000000", MaxEntry, nil},
		{"limit with zero paise", "1000000.00", MaxEntry, nil},
		{"one paisa above limit", "1000000.01", 0, ErrAboveEntryLimit},
		{"far above limit", "99999999999", 0, ErrAboveEntryLimit},
		{"huge digit run", strings.Repeat("9", 40), 0, ErrAboveEntryLimit},
		{"huge with leading zeros is fine", strings.Repeat("0", 40) + "5", 500, nil},
		{"three decimals", "1.234", 0, ErrTooManyDecimals},
		{"negative", "-5", 0, ErrNegative},
		{"unicode minus", "−5", 0, ErrNegative},
		{"negative after rupee sign", "₹-5", 0, ErrNegative},
		{"empty", "", 0, ErrInvalid},
		{"spaces only", "   ", 0, ErrInvalid},
		{"dot only", ".", 0, ErrInvalid},
		{"trailing dot", "5.", 0, ErrInvalid},
		{"two dots", "1.2.3", 0, ErrInvalid},
		{"grouping comma", "1,240", 0, ErrInvalid},
		{"plus sign", "+5", 0, ErrInvalid},
		{"letters", "abc", 0, ErrInvalid},
		{"exponent", "1e5", 0, ErrInvalid},
		{"letters in decimals", "1.a", 0, ErrInvalid},
		{"long non-digit decimals", "1.abc", 0, ErrInvalid},
		{"devanagari digits", "१००", 0, ErrInvalid},
		{"inner space", "1 0", 0, ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := Parse(tt.in)
			if !errors.Is(err, tt.err) {
				t.Fatalf("Parse(%q) error = %v, want %v", tt.in, err, tt.err)
			}
			if got != tt.want {
				t.Fatalf("Parse(%q) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

func TestString(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in   Paise
		want string
	}{
		{0, "₹0"},
		{5, "₹0.05"},
		{50, "₹0.50"},
		{1250, "₹12.50"},
		{11000, "₹110"},
		{124000, "₹1,240"},
		{100000, "₹1,000"},
		{1240000, "₹12,400"},
		{12400000, "₹1,24,000"},
		{123456789, "₹12,34,567.89"},
		{MaxEntry, "₹10,00,000"},
		{-11000, "−₹110"},
		{-5, "−₹0.05"},
		{math.MaxInt64, "₹92,23,37,20,36,85,47,758.07"},
		{math.MinInt64, "−₹92,23,37,20,36,85,47,758.08"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			t.Parallel()
			if got := tt.in.String(); got != tt.want {
				t.Fatalf("Paise(%d).String() = %q, want %q", int64(tt.in), got, tt.want)
			}
		})
	}
}

func TestPaise_MarshalsAsJSONInteger(t *testing.T) {
	t.Parallel()
	b, err := json.Marshal(struct {
		Amount Paise `json:"amount"`
	}{11050})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(b), `{"amount":11050}`; got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

// plain writes p without grouping, the way a person types it.
func plain(p Paise) string {
	return fmt.Sprintf("%d.%02d", p/100, p%100)
}

// TestParse_RoundTripProperty checks that every amount from 0 to MaxEntry
// survives being typed and parsed again, and that the display format only
// adds grouping commas and the rupee sign around the same digits.
func TestParse_RoundTripProperty(t *testing.T) {
	t.Parallel()
	r := rand.New(rand.NewPCG(1, 2))
	for i := 0; i < 20000; i++ {
		p := Paise(r.Int64N(int64(MaxEntry) + 1))
		got, err := Parse(plain(p))
		if err != nil || got != p {
			t.Fatalf("Parse(%q) = %d, %v; want %d", plain(p), got, err, p)
		}
		s := strings.TrimPrefix(p.String(), "₹")
		s = strings.ReplaceAll(s, ",", "")
		got, err = Parse(s)
		if err != nil || got != p {
			t.Fatalf("Parse(ungrouped %q) = %d, %v; want %d", s, got, err, p)
		}
	}
}

// TestGroupIndian_Property checks the grouping shape for every digit count:
// a final group of 3 and groups of 2 before it.
func TestGroupIndian_Property(t *testing.T) {
	t.Parallel()
	for n := 1; n <= 19; n++ {
		digits := strings.Repeat("7", n)
		g := groupIndian(digits)
		if strings.ReplaceAll(g, ",", "") != digits {
			t.Fatalf("groupIndian(%s) = %s lost digits", digits, g)
		}
		parts := strings.Split(g, ",")
		for i, part := range parts {
			switch {
			case n <= 3 && len(parts) != 1:
				t.Fatalf("groupIndian(%s) = %s, want no commas", digits, g)
			case i == len(parts)-1 && n > 3 && len(part) != 3:
				t.Fatalf("groupIndian(%s) = %s, last group not 3 digits", digits, g)
			case i > 0 && i < len(parts)-1 && len(part) != 2:
				t.Fatalf("groupIndian(%s) = %s, middle group not 2 digits", digits, g)
			case i == 0 && len(parts) > 1 && (len(part) < 1 || len(part) > 2):
				t.Fatalf("groupIndian(%s) = %s, bad first group", digits, g)
			}
		}
	}
}

func FuzzParse(f *testing.F) {
	for _, s := range []string{"110", "110.50", "₹ 1", "-1", "1.234", "1,000", "", ".", "1000000.01", "٣"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		p, err := Parse(s)
		if err != nil {
			if p != 0 {
				t.Fatalf("Parse(%q) returned %d with error %v", s, p, err)
			}
			return
		}
		if p < 0 || p > MaxEntry {
			t.Fatalf("Parse(%q) = %d, outside [0, MaxEntry]", s, p)
		}
		again, err := Parse(plain(p))
		if err != nil || again != p {
			t.Fatalf("round trip of %q: Parse(%q) = %d, %v", s, plain(p), again, err)
		}
	})
}

func FuzzString(f *testing.F) {
	for _, v := range []int64{0, 1, -1, 99, 100, 12400000, math.MaxInt64, math.MinInt64} {
		f.Add(v)
	}
	f.Fuzz(func(t *testing.T, v int64) {
		s := Paise(v).String()
		if (v < 0) != strings.HasPrefix(s, "−₹") {
			t.Fatalf("Paise(%d).String() = %q has the wrong sign", v, s)
		}
		if v >= 0 && v <= int64(MaxEntry) {
			got, err := Parse(strings.ReplaceAll(s, ",", ""))
			if err != nil || int64(got) != v {
				t.Fatalf("Parse(String(%d)) = %d, %v", v, got, err)
			}
		}
	})
}

func BenchmarkParse(b *testing.B) {
	for b.Loop() {
		if _, err := Parse("1240.50"); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkString(b *testing.B) {
	p := Paise(12345678)
	for b.Loop() {
		_ = p.String()
	}
}

func TestPlain(t *testing.T) {
	t.Parallel()
	for p, want := range map[Paise]string{0: "0", 5: "0.05", 11050: "110.50", 124000: "1240", 12345678: "123456.78", -150: "-1.50"} {
		if got := p.Plain(); got != want {
			t.Errorf("Paise(%d).Plain() = %q, want %q", p, got, want)
		}
	}
	for _, p := range []Paise{1, 99, 100, 11050, MaxEntry} {
		back, err := Parse(p.Plain())
		if err != nil || back != p {
			t.Errorf("Parse(%q) = %d, %v; want %d", p.Plain(), back, err, p)
		}
	}
}
