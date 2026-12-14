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

// Secret errors.
var (
	ErrHashInvalid = errors.New("auth: stored password hash is not readable")
)

// HashParams are argon2id's cost settings. They are stored in every hash,
// so raising them later doesn't break existing passwords.
type HashParams struct {
	Time    uint32
	Memory  uint32 // KiB
	Threads uint8
}

// DefaultHashParams is RFC 9106's second recommended option (64 MiB),
// about 0.2 s on the reference laptop: slow for a thief with the file,
// unnoticeable when signing in.
var DefaultHashParams = HashParams{Time: 3, Memory: 64 * 1024, Threads: 4}

const (
	saltLen = 16
	keyLen  = 32
)

// HashSecret returns an argon2id hash of secret with a fresh salt read from rnd,
// encoded with its parameters as "argon2id$v=19$m=…,t=…,p=…$salt$key".
func HashSecret(secret string, p HashParams, rnd io.Reader) ([]byte, error) {
	salt := make([]byte, saltLen)
	if _, err := io.ReadFull(rnd, salt); err != nil {
		return nil, fmt.Errorf("read salt: %w", err)
	}
	key := argon2.IDKey([]byte(secret), salt, p.Time, p.Memory, p.Threads, keyLen)
	enc := base64.RawStdEncoding
	return fmt.Appendf(nil, "argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, p.Memory, p.Time, p.Threads, enc.EncodeToString(salt), enc.EncodeToString(key)), nil
}

// VerifySecret reports whether secret matches hash, comparing in constant time.
func VerifySecret(hash []byte, secret string) (bool, error) {
	if len(hash) == 0 {
		return false, ErrHashInvalid
	}
	p, salt, key, err := parseHash(hash)
	if err != nil {
		return false, err
	}
	got := argon2.IDKey([]byte(secret), salt, p.Time, p.Memory, p.Threads, uint32(len(key))) //nolint:gosec // key length is 32, read from our own hash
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
