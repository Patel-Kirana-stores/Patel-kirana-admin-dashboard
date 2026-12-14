package auth

import (
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
)

func TestSessionLive(t *testing.T) {
	t.Parallel()
	day := 24 * time.Hour
	s := testutil.T0
	for _, tt := range []struct {
		name          string
		lastUsed, now time.Time
		want          bool
	}{
		{"just started", s, s, true},
		{"used daily for 15 days", s.Add(15*day - time.Hour), s.Add(15 * day), true},
		{"past 15 days even if used", s.Add(15 * day), s.Add(15*day + time.Minute), false},
		{"6 days unused", s, s.Add(6 * day), true},
		{"7 days unused", s, s.Add(7 * day), true},
		{"over 7 days unused", s.Add(day), s.Add(8*day + time.Second), false},
		{"clock a little behind", s, s.Add(-30 * time.Minute), true},
		{"clock set back", s, s.Add(-2 * time.Hour), false},
	} {
		if got := SessionLive(s, tt.lastUsed, tt.now); got != tt.want {
			t.Errorf("%s: SessionLive = %v, want %v", tt.name, got, tt.want)
		}
	}
}
