package auth

import (
	"fmt"
	"time"
)

// Lockout policy (AGENTS.md §10): 5 wrong PINs → 30 s wait, and every
// further wrong PIN doubles the wait, up to an hour.
const (
	FreeTries   = 5
	FirstLock   = 30 * time.Second
	LongestLock = time.Hour
)

// LockFor is how long a person must wait after failures wrong PINs in a row.
func LockFor(failures int) time.Duration {
	if failures < FreeTries {
		return 0
	}
	d := FirstLock
	for i := FreeTries; i < failures; i++ {
		d *= 2
		if d >= LongestLock {
			return LongestLock
		}
	}
	return d
}

// LockedError says a person must wait before trying their PIN again.
type LockedError struct {
	Until time.Time
}

func (e *LockedError) Error() string {
	return fmt.Sprintf("auth: too many wrong PINs, locked until %s", e.Until.UTC().Format(time.RFC3339))
}

// Wait is how long is left at now, rounded up to a whole second.
func (e *LockedError) Wait(now time.Time) time.Duration {
	d := e.Until.Sub(now)
	if d <= 0 {
		return 0
	}
	return (d + time.Second - 1).Truncate(time.Second)
}
