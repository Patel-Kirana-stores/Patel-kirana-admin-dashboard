// Command release makes the signing key for app updates and signs each
// release's feed file (ADR 0016). The private key stays on the owner's
// release laptop and its backup, never in the repo.
//
//	go run ./scripts/release keygen -out C:\Users\me\.pks\release-signing.key
//	go run ./scripts/release sign -key <key file> -exe apps/desktop/bin/StoreManager.exe \
//	    -version 0.2.0 -url https://…/StoreManager.exe -notes "…" -out latest.json
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/update"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, time.Now); err != nil {
		fmt.Fprintln(os.Stderr, "release:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer, now func() time.Time) error {
	if len(args) == 0 {
		return errors.New("want a command: keygen or sign")
	}
	switch args[0] {
	case "keygen":
		return keygen(args[1:], out)
	case "sign":
		return sign(args[1:], out, now)
	}
	return fmt.Errorf("unknown command %q", args[0])
}

func keygen(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("keygen", flag.ContinueOnError)
	path := fs.String("out", "", "where to write the private key (outside the repo)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *path == "" {
		return errors.New("keygen needs -out")
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return fmt.Errorf("make key: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(*path), 0o700); err != nil {
		return fmt.Errorf("make key folder: %w", err)
	}
	// O_EXCL: never overwrite a key, or every installed app stops updating.
	f, err := os.OpenFile(*path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("write key: %w", err)
	}
	_, werr := fmt.Fprintln(f, base64.StdEncoding.EncodeToString(priv.Seed()))
	if err := errors.Join(werr, f.Close()); err != nil {
		return fmt.Errorf("write key: %w", err)
	}
	_, err = fmt.Fprintf(out, "Private key written to %s. Back it up; never commit it.\nPublic key for apps/desktop/update.go:\n%s\n",
		*path, base64.StdEncoding.EncodeToString(pub))
	return err
}

func sign(args []string, out io.Writer, now func() time.Time) error {
	fs := flag.NewFlagSet("sign", flag.ContinueOnError)
	keyPath := fs.String("key", "", "private key file from keygen")
	exe := fs.String("exe", "", "the built StoreManager.exe")
	version := fs.String("version", "", "this release's version, e.g. 0.2.0")
	addr := fs.String("url", "", "https address the exe will be downloaded from")
	notes := fs.String("notes", "", "one line for the owner")
	dst := fs.String("out", "latest.json", "feed file to write")
	if err := fs.Parse(args); err != nil {
		return err
	}
	key, err := readKey(*keyPath)
	if err != nil {
		return err
	}
	body, err := os.ReadFile(*exe)
	if err != nil {
		return fmt.Errorf("read exe: %w", err)
	}
	sum := sha256.Sum256(body)
	m := update.Manifest{
		Version: *version, URL: *addr, SHA256: hex.EncodeToString(sum[:]), Size: int64(len(body)),
		Notes: *notes, Published: now().UTC().Format(time.RFC3339),
	}
	raw, err := update.Sign(key, m)
	if err != nil {
		return err
	}
	if err := os.WriteFile(*dst, append(raw, '\n'), 0o600); err != nil {
		return fmt.Errorf("write feed: %w", err)
	}
	_, err = fmt.Fprintf(out, "Signed %s %s (%d bytes, sha256 %s) into %s\n", filepath.Base(*exe), m.Version, m.Size, m.SHA256, *dst)
	return err
}

func readKey(path string) (ed25519.PrivateKey, error) {
	raw, err := os.ReadFile(path) //nolint:gosec // a path the owner gives on the command line
	if err != nil {
		return nil, fmt.Errorf("read key: %w", err)
	}
	seed, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(raw)))
	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, errors.New("the key file isn't a release key")
	}
	return ed25519.NewKeyFromSeed(seed), nil
}
