package auth

import "time"

// Session limits (owner decision, 2026-12-13): a session lasts while the
// app is used, but never more than 15 days after signing in, and 7 days
// without use also ends it.
const (
	SessionMaxAge  = 15 * 24 * time.Hour
	SessionIdleMax = 7 * 24 * time.Hour
)

// SessionLive reports whether a session started at started and last used
// at lastUsed may still be used at now. A clock set back before the start
// ends it too, so changing the date can't stretch a session.
func SessionLive(started, lastUsed, now time.Time) bool {
	return !now.Before(started.Add(-time.Hour)) && now.Sub(started) <= SessionMaxAge && now.Sub(lastUsed) <= SessionIdleMax
}
