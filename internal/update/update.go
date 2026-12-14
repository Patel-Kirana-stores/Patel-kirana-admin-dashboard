// Package update keeps StoreManager.exe current without a paid
// code-signing certificate (ADR 0016). Each release publishes a small
// feed file: a manifest (version, download address, SHA-256, size) signed
// with an ed25519 key that only the owner's release laptop holds. The app
// carries the public key, so it installs nothing that key didn't sign.
package update

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Limits on what is read from the network.
const (
	MaxFeedBytes = 64 << 10 // the feed is a few hundred bytes
	MaxExeBytes  = 64 << 20 // the app is held to 25 MB (AGENTS.md §6.1)
	maxNotes     = 500
)

// Errors a caller can tell apart.
var (
	ErrSignature = errors.New("update: the feed isn't signed by the release key")
	ErrManifest  = errors.New("update: the feed is malformed")
	ErrDownload  = errors.New("update: the download doesn't match the signed manifest")
)

// Manifest describes one release.
type Manifest struct {
	Version   string `json:"version"`   // "1.2.3"
	URL       string `json:"url"`       // https address of StoreManager.exe
	SHA256    string `json:"sha256"`    // lower-case hex
	Size      int64  `json:"size"`      // bytes
	Notes     string `json:"notes"`     // one line for the owner
	Published string `json:"published"` // RFC 3339
}

// feed is the file the app downloads: the manifest's exact bytes and
// their signature, so nothing is re-encoded before checking.
type feed struct {
	Manifest  string `json:"manifest"`  // base64 of the manifest JSON
	Signature string `json:"signature"` // base64 ed25519 signature of those bytes
}

// Sign returns the feed file for m.
func Sign(key ed25519.PrivateKey, m Manifest) ([]byte, error) {
	if err := m.valid(); err != nil {
		return nil, err
	}
	body, err := json.Marshal(m)
	if err != nil {
		return nil, fmt.Errorf("encode manifest: %w", err)
	}
	return json.MarshalIndent(feed{
		Manifest:  base64.StdEncoding.EncodeToString(body),
		Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(key, body)),
	}, "", "  ")
}

// Verify checks a feed file against the release key and returns its
// manifest.
func Verify(key ed25519.PublicKey, raw []byte) (Manifest, error) {
	var f feed
	if err := strictDecode(raw, &f); err != nil {
		return Manifest{}, err
	}
	body, err1 := base64.StdEncoding.DecodeString(f.Manifest)
	sig, err2 := base64.StdEncoding.DecodeString(f.Signature)
	if err := errors.Join(err1, err2); err != nil {
		return Manifest{}, fmt.Errorf("%w: %w", ErrManifest, err)
	}
	if len(key) != ed25519.PublicKeySize || !ed25519.Verify(key, body, sig) {
		return Manifest{}, ErrSignature
	}
	var m Manifest
	if err := strictDecode(body, &m); err != nil {
		return Manifest{}, err
	}
	return m, m.valid()
}

func strictDecode(raw []byte, v any) error {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		return fmt.Errorf("%w: %w", ErrManifest, err)
	}
	if d.More() {
		return fmt.Errorf("%w: trailing data", ErrManifest)
	}
	return nil
}

func (m Manifest) valid() error {
	var bad []string
	if _, err := parseVersion(m.Version); err != nil {
		bad = append(bad, "version")
	}
	if u, err := url.Parse(m.URL); err != nil || u.Scheme != "https" || u.Host == "" {
		bad = append(bad, "url")
	}
	if h, err := hex.DecodeString(m.SHA256); err != nil || len(h) != sha256.Size || m.SHA256 != strings.ToLower(m.SHA256) {
		bad = append(bad, "sha256")
	}
	if m.Size <= 0 || m.Size > MaxExeBytes {
		bad = append(bad, "size")
	}
	if len(m.Notes) > maxNotes {
		bad = append(bad, "notes")
	}
	if _, err := time.Parse(time.RFC3339, m.Published); err != nil {
		bad = append(bad, "published")
	}
	if len(bad) > 0 {
		return fmt.Errorf("%w: bad %s", ErrManifest, strings.Join(bad, ", "))
	}
	return nil
}

// parseVersion reads "1.2.3" (an optional leading "v" is allowed).
func parseVersion(v string) ([3]int, error) {
	var out [3]int
	parts := strings.Split(strings.TrimPrefix(v, "v"), ".")
	if len(parts) != 3 {
		return out, fmt.Errorf("version %q: want major.minor.patch", v)
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 || n > 1<<20 || (len(p) > 1 && p[0] == '0') {
			return out, fmt.Errorf("version %q: bad number %q", v, p)
		}
		out[i] = n
	}
	return out, nil
}

// Newer reports whether version a is later than b.
func Newer(a, b string) (bool, error) {
	x, err := parseVersion(a)
	if err != nil {
		return false, err
	}
	y, err := parseVersion(b)
	if err != nil {
		return false, err
	}
	for i := range x {
		if x[i] != y[i] {
			return x[i] > y[i], nil
		}
	}
	return false, nil
}

// Client returns an HTTP client for update checks: time limits, and no
// redirect away from https (release downloads redirect to a CDN).
func Client() *http.Client {
	return &http.Client{
		Timeout: 10 * time.Minute, // a slow shop connection and a 20 MB file
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if req.URL.Scheme != "https" {
				return errors.New("update: redirect away from https")
			}
			if len(via) >= 5 {
				return errors.New("update: too many redirects")
			}
			return nil
		},
	}
}

// Checker finds and downloads new releases.
type Checker struct {
	HTTP    *http.Client
	Feed    string // https address of the feed file
	Key     ed25519.PublicKey
	Current string // this app's version
}

// Check returns the latest release and whether it is newer than Current.
func (c *Checker) Check(ctx context.Context) (Manifest, bool, error) {
	raw, err := c.get(ctx, c.Feed, MaxFeedBytes)
	if err != nil {
		return Manifest{}, false, err
	}
	m, err := Verify(c.Key, raw)
	if err != nil {
		return Manifest{}, false, err
	}
	newer, err := Newer(m.Version, c.Current)
	if err != nil {
		return Manifest{}, false, err
	}
	return m, newer, nil
}

// Download saves the release's exe to dst, but only if its size and
// SHA-256 match the signed manifest.
func (c *Checker) Download(ctx context.Context, m Manifest, dst string) (err error) {
	resp, err := c.open(ctx, m.URL)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, resp.Body.Close()) }()
	part := dst + ".part"
	f, err := os.OpenFile(part, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600) //nolint:gosec // our own folder
	if err != nil {
		return fmt.Errorf("save update: %w", err)
	}
	h := sha256.New()
	n, copyErr := io.Copy(io.MultiWriter(f, h), io.LimitReader(resp.Body, m.Size+1))
	if err := errors.Join(copyErr, f.Sync(), f.Close()); err != nil {
		return errors.Join(fmt.Errorf("save update: %w", err), os.Remove(part))
	}
	if n != m.Size || hex.EncodeToString(h.Sum(nil)) != m.SHA256 {
		return errors.Join(fmt.Errorf("%w: got %d bytes", ErrDownload, n), os.Remove(part))
	}
	if err := os.Rename(part, dst); err != nil {
		return errors.Join(fmt.Errorf("save update: %w", err), os.Remove(part))
	}
	return nil
}

func (c *Checker) get(ctx context.Context, addr string, limit int64) (_ []byte, err error) {
	resp, err := c.open(ctx, addr)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, resp.Body.Close()) }()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", addr, err)
	}
	if int64(len(raw)) > limit {
		return nil, fmt.Errorf("%w: feed too large", ErrManifest)
	}
	return raw, nil
}

func (c *Checker) open(ctx context.Context, addr string) (*http.Response, error) {
	if u, err := url.Parse(addr); err != nil || u.Scheme != "https" {
		return nil, fmt.Errorf("update: %q is not an https address", addr)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, addr, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("update request: %w", err)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch %s: %w", addr, err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, errors.Join(fmt.Errorf("fetch %s: status %d", addr, resp.StatusCode), resp.Body.Close())
	}
	return resp, nil
}
