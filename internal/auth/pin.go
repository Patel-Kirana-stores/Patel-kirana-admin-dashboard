package auth

import (
	"bytes"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

// PIN length limits (PRD F5, DESIGN.md §6.1).
const (
	MinPINDigits = 4
	MaxPINDigits = 6
)

// PIN errors.
var (
	ErrPINFormat   = errors.New("auth: a PIN is 4 to 6 digits")
	ErrPINWeak     = errors.New("auth: PIN is too easy to guess")
	ErrPINMismatch = errors.New("auth: the two PINs don't match")
	ErrWrongPIN    = errors.New("auth: wrong PIN")
	ErrNoPIN       = errors.New("auth: no PIN set")
	ErrHashInvalid = errors.New("auth: stored PIN hash is not readable")
)

// HashParams are argon2id's cost settings. They are stored in every hash,
// so raising them later doesn't break existing PINs.
type HashParams struct {
	Time    uint32
	Memory  uint32 // KiB
	Threads uint8
}

// DefaultHashParams is RFC 9106's second recommended option (64 MiB),
// about 0.2 s on the reference laptop: slow for a thief with the file,
// unnoticeable at the counter.
var DefaultHashParams = HashParams{Time: 3, Memory: 64 * 1024, Threads: 4}

const (
	saltLen = 16
	keyLen  = 32
)

// CheckPIN reports whether pin is an acceptable new PIN: 4 to 6 digits, not
// one digit repeated and not a straight run such as 1234 or 9876.
func CheckPIN(pin string) error {
	if len(pin) < MinPINDigits || len(pin) > MaxPINDigits {
		return ErrPINFormat
	}
	for i := 0; i < len(pin); i++ {
		if pin[i] < '0' || pin[i] > '9' {
			return ErrPINFormat
		}
	}
	same, up, down := true, true, true
	for i := 1; i < len(pin); i++ {
		d := int(pin[i]) - int(pin[i-1])
		same = same && d == 0
		up = up && d == 1
		down = down && d == -1
	}
	if same || up || down {
		return ErrPINWeak
	}
	return nil
}

// HashPIN returns an argon2id hash of pin with a fresh salt read from rnd,
// encoded with its parameters as "argon2id$v=19$m=…,t=…,p=…$salt$key".
func HashPIN(pin string, p HashParams, rnd io.Reader) ([]byte, error) {
	salt := make([]byte, saltLen)
	if _, err := io.ReadFull(rnd, salt); err != nil {
		return nil, fmt.Errorf("read salt: %w", err)
	}
	key := argon2.IDKey([]byte(pin), salt, p.Time, p.Memory, p.Threads, keyLen)
	enc := base64.RawStdEncoding
	return fmt.Appendf(nil, "argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, p.Memory, p.Time, p.Threads, enc.EncodeToString(salt), enc.EncodeToString(key)), nil
}

// VerifyPIN reports whether pin matches hash, comparing in constant time.
func VerifyPIN(hash []byte, pin string) (bool, error) {
	if len(hash) == 0 {
		return false, ErrNoPIN
	}
	p, salt, key, err := parseHash(hash)
	if err != nil {
		return false, err
	}
	got := argon2.IDKey([]byte(pin), salt, p.Time, p.Memory, p.Threads, uint32(len(key))) //nolint:gosec // key length is 32, read from our own hash
	return subtle.ConstantTimeCompare(got, key) == 1, nil
}

func parseHash(hash []byte) (HashParams, []byte, []byte, error) {
	parts := bytes.Split(hash, []byte("$"))
	if len(parts) != 5 || string(parts[0]) != "argon2id" || string(parts[1]) != fmt.Sprintf("v=%d", argon2.Version) {
		return HashParams{}, nil, nil, ErrHashInvalid
	}
	var p HashParams
	for _, kv := range strings.Split(string(parts[2]), ",") {
		k, v, ok := strings.Cut(kv, "=")
		n, err := strconv.ParseUint(v, 10, 32)
		if !ok || err != nil || n == 0 {
			return HashParams{}, nil, nil, ErrHashInvalid
		}
		switch k {
		case "m":
			p.Memory = uint32(n)
		case "t":
			p.Time = uint32(n)
		case "p":
			if n > 255 {
				return HashParams{}, nil, nil, ErrHashInvalid
			}
			p.Threads = uint8(n)
		default:
			return HashParams{}, nil, nil, ErrHashInvalid
		}
	}
	enc := base64.RawStdEncoding
	salt, err1 := enc.DecodeString(string(parts[3]))
	key, err2 := enc.DecodeString(string(parts[4]))
	if err1 != nil || err2 != nil || len(salt) < 8 || len(key) < 16 || p.Memory == 0 || p.Time == 0 || p.Threads == 0 {
		return HashParams{}, nil, nil, ErrHashInvalid
	}
	return p, salt, key, nil
}
