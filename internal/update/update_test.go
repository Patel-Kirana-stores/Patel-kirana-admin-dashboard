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
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var seed = bytes.Repeat([]byte{7}, ed25519.SeedSize)

func keys() (ed25519.PublicKey, ed25519.PrivateKey) {
	priv := ed25519.NewKeyFromSeed(seed)
	return priv.Public().(ed25519.PublicKey), priv
}

func manifestFor(exe []byte, addr string) Manifest {
	sum := sha256.Sum256(exe)
	return Manifest{Version: "0.2.0", URL: addr, SHA256: hex.EncodeToString(sum[:]), Size: int64(len(exe)), Notes: "Restore from the cloud", Published: "2026-12-14T10:00:00Z"}
}

func TestSignVerify_RoundTripAndTampering(t *testing.T) {
	t.Parallel()
	pub, priv := keys()
	m := manifestFor([]byte("exe"), "https://example.com/StoreManager.exe")
	raw, err := Sign(priv, m)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Verify(pub, raw)
	if err != nil || got != m {
		t.Fatalf("Verify = %+v, %v", got, err)
	}

	var f feed
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	body, _ := base64.StdEncoding.DecodeString(f.Manifest)
	tampered := f
	tampered.Manifest = base64.StdEncoding.EncodeToString(bytes.Replace(body, []byte("0.2.0"), []byte("9.9.9"), 1))
	otherPub, _, _ := ed25519.GenerateKey(nil)
	cases := map[string]struct {
		key ed25519.PublicKey
		raw []byte
		err error
	}{
		"changed manifest": {pub, mustJSON(t, tampered), ErrSignature},
		"another key":      {otherPub, raw, ErrSignature},
		"no key":           {nil, raw, ErrSignature},
		"not json":         {pub, []byte("<html>"), ErrManifest},
		"unknown field":    {pub, []byte(`{"manifest":"","signature":"","x":1}`), ErrManifest},
		"trailing data":    {pub, append(append([]byte{}, raw...), []byte(" {}")...), ErrManifest},
		"bad base64":       {pub, []byte(`{"manifest":"!!","signature":"!!"}`), ErrManifest},
	}
	for name, c := range cases {
		if _, err := Verify(c.key, c.raw); !errors.Is(err, c.err) {
			t.Errorf("%s: err = %v, want %v", name, err, c.err)
		}
	}
}

func TestVerify_ChecksEveryFieldOfASignedManifest(t *testing.T) {
	t.Parallel()
	pub, priv := keys()
	good := manifestFor([]byte("exe"), "https://example.com/a.exe")
	for name, change := range map[string]func(*Manifest){
		"version":   func(m *Manifest) { m.Version = "1.2" },
		"leading 0": func(m *Manifest) { m.Version = "1.02.3" },
		"http":      func(m *Manifest) { m.URL = "http://example.com/a.exe" },
		"sha":       func(m *Manifest) { m.SHA256 = "abc" },
		"upper sha": func(m *Manifest) { m.SHA256 = strings.ToUpper(m.SHA256) },
		"size":      func(m *Manifest) { m.Size = MaxExeBytes + 1 },
		"notes":     func(m *Manifest) { m.Notes = strings.Repeat("x", maxNotes+1) },
		"published": func(m *Manifest) { m.Published = "yesterday" },
	} {
		m := good
		change(&m)
		if _, err := Sign(priv, m); !errors.Is(err, ErrManifest) {
			t.Errorf("Sign with bad %s: %v", name, err)
		}
		body, _ := json.Marshal(m)
		raw := mustJSON(t, feed{Manifest: base64.StdEncoding.EncodeToString(body), Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(priv, body))})
		if _, err := Verify(pub, raw); !errors.Is(err, ErrManifest) {
			t.Errorf("Verify with bad %s: %v", name, err)
		}
	}
}

func TestNewer(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"0.2.0", "0.1.0", true}, {"v1.0.0", "0.9.9", true}, {"0.1.10", "0.1.9", true},
		{"0.1.0", "0.1.0", false}, {"0.1.0", "0.2.0", false},
	} {
		if got, err := Newer(c.a, c.b); err != nil || got != c.want {
			t.Errorf("Newer(%s, %s) = %v, %v", c.a, c.b, got, err)
		}
	}
	if _, err := Newer("x", "0.1.0"); err == nil {
		t.Error("bad first version accepted")
	}
	if _, err := Newer("0.1.0", "0.1.0.0"); err == nil {
		t.Error("bad second version accepted")
	}
}

// release serves a signed feed and the exe over TLS.
func release(t *testing.T, exe []byte, edit func(*Manifest)) (*Checker, Manifest) {
	t.Helper()
	pub, priv := keys()
	var m Manifest
	mux := http.NewServeMux()
	srv := httptest.NewTLSServer(mux)
	t.Cleanup(srv.Close)
	m = manifestFor(exe, srv.URL+"/StoreManager.exe")
	if edit != nil {
		edit(&m)
	}
	raw, err := Sign(priv, m)
	if err != nil {
		t.Fatal(err)
	}
	mux.HandleFunc("GET /latest.json", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(raw) })
	mux.HandleFunc("GET /StoreManager.exe", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(exe) })
	mux.HandleFunc("GET /big.json", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(make([]byte, MaxFeedBytes+1)) })
	return &Checker{HTTP: srv.Client(), Feed: srv.URL + "/latest.json", Key: pub, Current: "0.1.0"}, m
}

func TestChecker_FindsDownloadsAndInstalls(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	exe := []byte("new StoreManager build")
	c, _ := release(t, exe, nil)
	m, newer, err := c.Check(ctx)
	if err != nil || !newer || m.Version != "0.2.0" {
		t.Fatalf("Check = %+v, %v, %v", m, newer, err)
	}
	c.Current = "0.2.0"
	if _, newer, _ := c.Check(ctx); newer {
		t.Fatal("same version reported as newer")
	}

	dir := t.TempDir()
	app := filepath.Join(dir, "StoreManager.exe")
	if err := os.WriteFile(app, []byte("running build"), 0o600); err != nil {
		t.Fatal(err)
	}
	if Ready(app) {
		t.Fatal("ready before a download")
	}
	if err := c.Download(ctx, m, Staged(app)); err != nil {
		t.Fatal(err)
	}
	if !Ready(app) {
		t.Fatal("not ready after the download")
	}
	if err := Install(app); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(app); !bytes.Equal(b, exe) {
		t.Fatalf("app is %q", b)
	}
	if b, _ := os.ReadFile(old(app)); string(b) != "running build" {
		t.Fatalf("old version is %q", b)
	}
	// A second update replaces the last old version.
	if err := os.WriteFile(Staged(app), []byte("third"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Install(app); err != nil {
		t.Fatal(err)
	}
	Tidy(app)
	if _, err := os.Stat(old(app)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("old version left: %v", err)
	}
}

func TestChecker_RefusesWhatDoesNotMatch(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dir := t.TempDir()
	dst := filepath.Join(dir, "StoreManager.new.exe")

	c, m := release(t, []byte("the real build"), func(m *Manifest) { m.Size++ })
	if err := c.Download(ctx, m, dst); !errors.Is(err, ErrDownload) {
		t.Fatalf("short download: %v", err)
	}
	c, m = release(t, []byte("the real build"), func(m *Manifest) { m.SHA256 = strings.Repeat("0", 64) })
	if err := c.Download(ctx, m, dst); !errors.Is(err, ErrDownload) {
		t.Fatalf("wrong hash: %v", err)
	}
	if _, err := os.Stat(dst); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("a bad download was kept")
	}
	if _, err := os.Stat(dst + ".part"); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("a bad download's part file was kept")
	}

	c, _ = release(t, []byte("x"), func(m *Manifest) { m.Version = "0.0.9" })
	if _, newer, err := c.Check(ctx); err != nil || newer {
		t.Fatalf("older release: %v, %v", newer, err)
	}
	c.Current = "dev"
	if _, _, err := c.Check(ctx); err == nil {
		t.Fatal("a bad current version passed")
	}

	c, _ = release(t, []byte("x"), nil)
	feed := c.Feed
	for name, addr := range map[string]string{
		"not https": strings.Replace(feed, "https", "http", 1),
		"missing":   strings.Replace(feed, "latest.json", "nope.json", 1),
		"too large": strings.Replace(feed, "latest.json", "big.json", 1),
		"bad url":   "https://%zz",
		"no server": "https://127.0.0.1:1/latest.json",
	} {
		c.Feed = addr
		if _, _, err := c.Check(ctx); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
	c.Feed = feed
	c.Key = make(ed25519.PublicKey, ed25519.PublicKeySize)
	if _, _, err := c.Check(ctx); !errors.Is(err, ErrSignature) {
		t.Fatalf("wrong key: %v", err)
	}
	if err := c.Download(ctx, Manifest{URL: "http://x"}, dst); err == nil {
		t.Fatal("http download accepted")
	}
	c2, m2 := release(t, []byte("x"), nil)
	if err := c2.Download(ctx, m2, filepath.Join(dir, "no-such-folder", "a.exe")); err == nil {
		t.Fatal("want an error for a missing folder")
	}
}

func TestInstall_PutsTheAppBackOnFailure(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	app := filepath.Join(dir, "StoreManager.exe")
	if err := os.WriteFile(app, []byte("running"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Install(app); err == nil { // nothing staged
		t.Fatal("want an error")
	}
	if b, _ := os.ReadFile(app); string(b) != "running" {
		t.Fatal("app not put back")
	}
	if err := Install(filepath.Join(dir, "missing.exe")); err == nil {
		t.Fatal("want an error for a missing app")
	}
	// A folder where the old version goes can't be removed.
	if err := os.MkdirAll(filepath.Join(old(app), "x"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := Install(app); err == nil {
		t.Fatal("want an error")
	}
}

func TestClient_RefusesRedirectsAwayFromHTTPS(t *testing.T) {
	t.Parallel()
	c := Client()
	https, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://example.com", http.NoBody)
	plain, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://example.com", http.NoBody)
	if err := c.CheckRedirect(https, nil); err != nil {
		t.Fatal(err)
	}
	if err := c.CheckRedirect(plain, nil); err == nil {
		t.Fatal("http redirect allowed")
	}
	if err := c.CheckRedirect(https, make([]*http.Request, 5)); err == nil {
		t.Fatal("endless redirects allowed")
	}
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func FuzzVerify(f *testing.F) {
	pub, priv := keys()
	raw, err := Sign(priv, manifestFor([]byte("x"), "https://example.com/a.exe"))
	if err != nil {
		f.Fatal(err)
	}
	f.Add(raw)
	f.Add([]byte(`{"manifest":"","signature":""}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		m, err := Verify(pub, b)
		if err == nil && m.valid() != nil {
			t.Fatalf("accepted an invalid manifest %+v", m)
		}
	})
}
