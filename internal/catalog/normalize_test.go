package catalog

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestNormalize(t *testing.T) {
	t.Parallel()
	tests := []struct{ in, want string }{
		{"TATA Salt", "tata salt"},
		{"Café Crème", "cafe creme"},
		{"ＡＢＣ１", "abc1"}, // full-width folds to ASCII
		{"नमक", "नमक"},
		{"चीनी", "चीनी"},   // Devanagari vowel signs are kept
		{"गेहूं", "गेहूं"}, // anusvara (a combining mark) is kept
		{"", ""},
	}
	for _, tt := range tests {
		if got := normalize(tt.in); got != tt.want {
			t.Errorf("normalize(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestTokens(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in   string
		want []string
	}{
		{"surf excel 500g", []string{"surf", "excel", "500", "g"}},
		{"1kg", []string{"1", "kg"}},
		{"parle-g", []string{"parle", "g"}},
		{"नमक-1kg", []string{"नमक", "1", "kg"}},
		{"  ,, ", nil},
		{"a", []string{"a"}},
	}
	for _, tt := range tests {
		if got := tokens(tt.in, nil); !slices.Equal(got, tt.want) {
			t.Errorf("tokens(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestWithinOneEdit(t *testing.T) {
	t.Parallel()
	tests := []struct {
		a, b string
		want bool
	}{
		{"surf", "surf", true},
		{"surf", "sruf", true},  // swap
		{"surf", "suf", true},   // deletion
		{"surf", "surfs", true}, // insertion
		{"surf", "serf", true},  // substitution
		{"biscut", "biscuit", true},
		{"surf", "rusf", false},
		{"surf", "su", false},
		{"atta", "tata", true}, // swap of the first two letters
		{"atta", "ttaa", false},
		{"", "a", true},
		{"ab", "ba", true},
	}
	for _, tt := range tests {
		if got := withinOneEdit([]rune(tt.a), []rune(tt.b)); got != tt.want {
			t.Errorf("withinOneEdit(%q, %q) = %v, want %v", tt.a, tt.b, got, tt.want)
		}
	}
}

// osa is the textbook optimal-string-alignment distance, to check the fast
// version against.
func osa(a, b []rune) int {
	d := make([][]int, len(a)+1)
	for i := range d {
		d[i] = make([]int, len(b)+1)
		d[i][0] = i
	}
	for j := range d[0] {
		d[0][j] = j
	}
	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			d[i][j] = min(d[i-1][j]+1, d[i][j-1]+1, d[i-1][j-1]+cost)
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				d[i][j] = min(d[i][j], d[i-2][j-2]+1)
			}
		}
	}
	return d[len(a)][len(b)]
}

func TestWithinOneEdit_MatchesTextbookDistance(t *testing.T) {
	t.Parallel()
	r := rand.New(rand.NewPCG(7, 11))
	alphabet := []rune("abcनम")
	word := func() []rune {
		w := make([]rune, r.IntN(6))
		for i := range w {
			w[i] = alphabet[r.IntN(len(alphabet))]
		}
		return w
	}
	for range 20_000 {
		a, b := word(), word()
		if got, want := withinOneEdit(a, b), osa(a, b) <= 1; got != want {
			t.Fatalf("withinOneEdit(%q, %q) = %v, distance %d", string(a), string(b), got, osa(a, b))
		}
	}
}

func FuzzNormalizeTokens(f *testing.F) {
	for _, s := range []string{"Tata Salt 1kg", "नमक", "Café", "ＡＢＣ", "\xff", "a-b_c"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		n := normalize(s)
		if utf8.ValidString(s) && !utf8.ValidString(n) {
			t.Fatalf("normalize(%q) = %q is not valid UTF-8", s, n)
		}
		for _, w := range tokens(n, nil) {
			if w == "" || !strings.Contains(n, w) {
				t.Fatalf("token %q of %q is empty or not a substring", w, n)
			}
			for _, r := range w {
				if classOf(r) == classSep {
					t.Fatalf("token %q contains separator %q", w, r)
				}
			}
		}
	})
}
