package voice

import (
	"slices"
	"strings"
)

// Candidate is a customer the heard name may mean.
type Candidate struct {
	ID   string
	Name string
}

// Scored is a candidate and how well the heard name fits it, 0–1.
type Scored struct {
	Candidate
	Score float64
}

// Sure is how well a name must fit to be taken without asking, and how far
// ahead of the next customer it must be.
const (
	Sure   = 0.8
	Margin = 0.1
)

// suffixes ride on a spoken name: "Rameshla", "Sunitaji", "Ramesh-bhai".
var suffixes = []string{"bhai", "bhau", "kade", "cha", "che", "chi", "ji", "la", "na", "ne", "ko"}

// Match ranks candidates by how well heard fits their name, best first,
// leaving out poor fits. Spellings are compared by sound, so "Shrikant",
// "Srikant" and "श्रीकांत" are the same.
func Match(heard string, cands []Candidate) []Scored {
	words := strings.Fields(heard)
	if len(words) == 0 {
		return nil
	}
	out := make([]Scored, 0, 4)
	for _, c := range cands {
		names := strings.Fields(c.Name)
		if len(names) == 0 {
			continue
		}
		total := 0.0
		for i, w := range words {
			best := 0.0
			for _, n := range names {
				best = max(best, similar(w, n))
			}
			if i == 0 && best < 0.6 {
				total = 0
				break
			}
			total += best
		}
		score := total / float64(len(words))
		if score >= 0.6 {
			out = append(out, Scored{Candidate: c, Score: score})
		}
	}
	slices.SortStableFunc(out, func(a, b Scored) int {
		switch {
		case a.Score > b.Score:
			return -1
		case a.Score < b.Score:
			return 1
		}
		return strings.Compare(a.Name, b.Name)
	})
	return out
}

// Pick returns the one customer the name surely means, if there is one.
func Pick(ranked []Scored) (Candidate, bool) {
	if len(ranked) == 0 || ranked[0].Score < Sure {
		return Candidate{}, false
	}
	if len(ranked) > 1 && ranked[0].Score-ranked[1].Score < Margin {
		return Candidate{}, false
	}
	return ranked[0].Candidate, true
}

// similar compares two words by sound, 1 for the same.
func similar(heard, name string) float64 {
	h, n := sound(heard), sound(name)
	best := ratio(h, n)
	for _, s := range suffixes {
		if t, ok := strings.CutSuffix(h, sound(s)); ok && len(t) >= 3 {
			best = max(best, ratio(t, n))
		}
	}
	return best
}

func ratio(a, b string) float64 {
	if a == "" || b == "" {
		return 0
	}
	ra, rb := []rune(a), []rune(b)
	d := distance(ra, rb)
	return 1 - float64(d)/float64(max(len(ra), len(rb)))
}

// distance is the Levenshtein distance.
func distance(a, b []rune) int {
	prev := make([]int, len(b)+1)
	cur := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev, cur = cur, prev
	}
	return prev[len(b)]
}
