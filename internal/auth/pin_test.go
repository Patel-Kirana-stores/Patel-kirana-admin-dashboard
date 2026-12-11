package auth

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"testing/iotest"
	"time"
)

func TestCheckPIN(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		pin  string
		want error
	}{
		{"2580", nil}, {"80951", nil}, {"130497", nil}, {"1123", nil},
		{"", ErrPINFormat}, {"123", ErrPINFormat}, {"1234567", ErrPINFormat},
		{"12a4", ErrPINFormat}, {"१२३४", ErrPINFormat}, {" 2580", ErrPINFormat},
		{"0000", ErrPINWeak}, {"999999", ErrPINWeak}, {"1234", ErrPINWeak},
		{"456789", ErrPINWeak}, {"9876", ErrPINWeak}, {"43210", ErrPINWeak},
	} {
		if err := CheckPIN(tt.pin); !errors.Is(err, tt.want) {
			t.Errorf("CheckPIN(%q) = %v, want %v", tt.pin, err, tt.want)
		}
	}
}

func TestHashPIN_VerifiesOnlyTheSamePIN(t *testing.T) {
	t.Parallel()
	rnd := bytes.NewReader(bytes.Repeat([]byte{1, 2, 3}, 100))
	h, err := HashPIN("2580", fastHash, rnd)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(h), "argon2id$v=19$m=64,t=1,p=1$") {
		t.Fatalf("hash = %s", h)
	}
	if strings.Contains(string(h), "2580") {
		t.Fatal("hash contains the PIN")
	}
	for pin, want := range map[string]bool{"2580": true, "2581": false, "": false, "25800": false} {
		ok, err := VerifyPIN(h, pin)
		if err != nil || ok != want {
			t.Errorf("VerifyPIN(%q) = %v, %v; want %v", pin, ok, err, want)
		}
	}
}

func TestHashPIN_SaltsEachHash(t *testing.T) {
	t.Parallel()
	a, _ := HashPIN("2580", fastHash, bytes.NewReader(bytes.Repeat([]byte{1}, 16)))
	b, _ := HashPIN("2580", fastHash, bytes.NewReader(bytes.Repeat([]byte{2}, 16)))
	if bytes.Equal(a, b) {
		t.Fatal("same PIN, different salts, same hash")
	}
}

func TestHashPIN_FailsWithoutRandomness(t *testing.T) {
	t.Parallel()
	if _, err := HashPIN("2580", fastHash, iotest.ErrReader(errors.New("no entropy"))); err == nil {
		t.Fatal("want an error")
	}
}

func TestHashPIN_DefaultParamsAreRFC9106Second(t *testing.T) {
	t.Parallel()
	if DefaultHashParams != (HashParams{Time: 3, Memory: 64 * 1024, Threads: 4}) {
		t.Fatalf("DefaultHashParams = %+v", DefaultHashParams)
	}
}

func TestVerifyPIN_RejectsUnreadableHashes(t *testing.T) {
	t.Parallel()
	good, _ := HashPIN("2580", fastHash, bytes.NewReader(make([]byte, 16)))
	parts := strings.Split(string(good), "$")
	for name, h := range map[string]string{
		"wrong algorithm": strings.Replace(string(good), "argon2id", "argon2i", 1),
		"wrong version":   strings.Replace(string(good), "v=19", "v=16", 1),
		"few parts":       "argon2id$v=19$m=64,t=1,p=1$abc",
		"bad param":       strings.Replace(string(good), "m=64", "m=x", 1),
		"zero param":      strings.Replace(string(good), "t=1", "t=0", 1),
		"unknown param":   strings.Replace(string(good), "p=1", "q=1", 1),
		"too many lanes":  strings.Replace(string(good), "p=1", "p=300", 1),
		"bad salt":        strings.Join([]string{parts[0], parts[1], parts[2], "!!", parts[4]}, "$"),
		"short key":       strings.Join([]string{parts[0], parts[1], parts[2], parts[3], "AAAA"}, "$"),
	} {
		if _, err := VerifyPIN([]byte(h), "2580"); !errors.Is(err, ErrHashInvalid) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
	if _, err := VerifyPIN(nil, "2580"); !errors.Is(err, ErrNoPIN) {
		t.Errorf("empty hash: %v", err)
	}
}

func TestLockFor_DoublesFromFiveFailuresUpToAnHour(t *testing.T) {
	t.Parallel()
	for n, want := range map[int]time.Duration{
		0: 0, 4: 0, 5: 30 * time.Second, 6: time.Minute, 7: 2 * time.Minute,
		10: 16 * time.Minute, 12: time.Hour, 50: time.Hour,
	} {
		if got := LockFor(n); got != want {
			t.Errorf("LockFor(%d) = %v, want %v", n, got, want)
		}
	}
}

func TestLockedError_WaitRoundsUp(t *testing.T) {
	t.Parallel()
	until := time.Date(2026, 1, 1, 10, 0, 30, 0, time.UTC)
	e := &LockedError{Until: until}
	if got := e.Wait(until.Add(-29500 * time.Millisecond)); got != 30*time.Second {
		t.Errorf("Wait = %v", got)
	}
	if got := e.Wait(until.Add(time.Second)); got != 0 {
		t.Errorf("Wait after = %v", got)
	}
	if !strings.Contains(e.Error(), "2026-01-01T10:00:30Z") {
		t.Errorf("Error() = %q", e.Error())
	}
}

func FuzzCheckPIN(f *testing.F) {
	for _, s := range []string{"2580", "1234", "", "12a4", "0000000"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, pin string) {
		if CheckPIN(pin) != nil {
			return
		}
		if len(pin) < MinPINDigits || len(pin) > MaxPINDigits {
			t.Fatalf("accepted %q of length %d", pin, len(pin))
		}
		for _, r := range pin {
			if r < '0' || r > '9' {
				t.Fatalf("accepted non-digit in %q", pin)
			}
		}
	})
}
