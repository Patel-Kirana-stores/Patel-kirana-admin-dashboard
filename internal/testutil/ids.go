// Package testutil holds builders and fixtures shared by tests.
// Nothing outside _test.go files imports it.
package testutil

import (
	"encoding/binary"
	"time"
)

// ID returns a deterministic UUID-shaped ID of any typed-ID kind, so tests
// can write testutil.ID[ids.CustomerID](1) and get the same value each run.
// The version nibble is 7 and the variant bits are RFC 9562.
func ID[T ~[16]byte](n uint64) T {
	var b [16]byte
	binary.BigEndian.PutUint64(b[8:], n)
	b[6] = 0x70
	b[8] = (b[8] & 0x3f) | 0x80
	return T(b)
}

// T0 is a fixed instant used as "now" in unit tests: 2026-12-11 10:42 IST.
var T0 = time.Date(2026, 12, 11, 5, 12, 0, 0, time.UTC)
