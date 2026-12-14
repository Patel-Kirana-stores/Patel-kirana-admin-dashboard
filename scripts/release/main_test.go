package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"os"
	"path/filepath"
	"regexp"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/update"
)

func TestKeygenThenSign_MakesAFeedTheAppAccepts(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	key := filepath.Join(dir, "keys", "release.key")
	var out bytes.Buffer
	if err := run([]string{"keygen", "-out", key}, &out, time.Now); err != nil {
		t.Fatal(err)
	}
	pubB64 := regexp.MustCompile(`(?m)^[A-Za-z0-9+/]{43}=$`).FindString(out.String())
	pub, err := base64.StdEncoding.DecodeString(pubB64)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		t.Fatalf("public key not printed: %q", out.String())
	}
	if err := run([]string{"keygen", "-out", key}, &out, time.Now); err == nil {
		t.Fatal("overwrote an existing key")
	}

	exe := filepath.Join(dir, "StoreManager.exe")
	if err := os.WriteFile(exe, []byte("build"), 0o600); err != nil {
		t.Fatal(err)
	}
	feed := filepath.Join(dir, "latest.json")
	at := func() time.Time { return time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC) }
	err = run([]string{"sign", "-key", key, "-exe", exe, "-version", "0.2.0", "-url", "https://example.com/StoreManager.exe", "-notes", "Restore", "-out", feed}, &out, at)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(feed)
	if err != nil {
		t.Fatal(err)
	}
	m, err := update.Verify(pub, raw)
	if err != nil || m.Version != "0.2.0" || m.Size != 5 || m.Published != "2026-12-14T10:00:00Z" {
		t.Fatalf("Verify = %+v, %v", m, err)
	}
}

func TestRun_Refusals(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.key")
	if err := os.WriteFile(bad, []byte("not a key"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	for name, args := range map[string][]string{
		"no command":     nil,
		"unknown":        {"publish"},
		"keygen no out":  {"keygen"},
		"keygen bad arg": {"keygen", "-nope"},
		"sign bad arg":   {"sign", "-nope"},
		"sign no key":    {"sign", "-key", filepath.Join(dir, "missing")},
		"sign bad key":   {"sign", "-key", bad},
	} {
		if err := run(args, &out, time.Now); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
	good := filepath.Join(dir, "good.key")
	if err := run([]string{"keygen", "-out", good}, &out, time.Now); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"sign", "-key", good, "-exe", filepath.Join(dir, "missing.exe")}, &out, time.Now); err == nil {
		t.Error("missing exe accepted")
	}
	exe := filepath.Join(dir, "a.exe")
	if err := os.WriteFile(exe, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"sign", "-key", good, "-exe", exe, "-version", "1", "-url", "https://x/a.exe"}, &out, time.Now); err == nil {
		t.Error("bad version accepted")
	}
}
