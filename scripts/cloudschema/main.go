// Command cloudschema creates the cloud tables (schema pks) in an empty
// Supabase project, without adding any store. It reads PKS_DATABASE_URL
// from the environment or from a .env file, and never prints it.
//
//	go run ./scripts/cloudschema -env .env
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/store/postgres"
)

func main() {
	envFile := flag.String("env", ".env", "file with PKS_DATABASE_URL=...")
	flag.Parse()
	if err := run(*envFile); err != nil {
		fmt.Fprintln(os.Stderr, "cloudschema:", err)
		os.Exit(1)
	}
}

func run(envFile string) error {
	url := os.Getenv("PKS_DATABASE_URL")
	if url == "" {
		var err error
		if url, err = fromFile(envFile); err != nil {
			return err
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	n, err := postgres.Migrate(ctx, url)
	if err != nil {
		return err
	}
	fmt.Printf("cloud schema ready: %d tables and views in schema pks\n", n)
	return nil
}

func fromFile(path string) (string, error) {
	f, err := os.Open(path) //nolint:gosec // a path the developer passes
	if err != nil {
		return "", fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close() //nolint:errcheck // read only
	s := bufio.NewScanner(f)
	for s.Scan() {
		k, v, ok := strings.Cut(strings.TrimSpace(s.Text()), "=")
		if ok && strings.TrimSpace(k) == "PKS_DATABASE_URL" {
			return strings.Trim(strings.TrimSpace(v), `"'`), nil
		}
	}
	return "", errors.New("PKS_DATABASE_URL not found")
}
