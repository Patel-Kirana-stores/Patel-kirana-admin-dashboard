// Command seed loads a product CSV into a desktop data folder, as the
// store's owner, for development, demos and screenshots. Never used by the
// shipped app.
//
//	go run ./scripts/seed -data C:\scratch\pks scripts/seed/products-sample.csv
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/catalog"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/store/sqlite"
)

func main() {
	data := flag.String("data", "", "data folder (the app's PKS_DATA_DIR)")
	flag.Parse()
	if err := run(context.Background(), *data, flag.Args()); err != nil {
		fmt.Fprintln(os.Stderr, "seed:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, dir string, files []string) (err error) {
	if dir == "" || !filepath.IsAbs(dir) || len(files) != 1 {
		return errors.New("usage: seed -data <absolute folder> <products.csv>")
	}
	text, err := os.ReadFile(files[0])
	if err != nil {
		return fmt.Errorf("read csv: %w", err)
	}
	db, err := sqlite.Open(ctx, filepath.Join(dir, "data", "store.db"))
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer func() { err = errors.Join(err, db.Close(context.WithoutCancel(ctx))) }()
	id, err := db.Bootstrap(ctx, time.Now())
	if err != nil {
		return fmt.Errorf("identity: %w", err)
	}
	cat, err := catalog.Open(ctx, db, catalog.Config{Store: id.Store, Device: id.Device, Now: time.Now, NewID: ids.New[[16]byte]})
	if err != nil {
		return fmt.Errorf("catalogue: %w", err)
	}
	res, err := cat.Import(ctx, auth.Actor{Person: id.Owner, Role: auth.RoleOwner}, string(text))
	if err != nil {
		return fmt.Errorf("import: %w", err)
	}
	fmt.Printf("imported: %d new, %d updated, %d unchanged, %d skipped\n", res.New, res.Updated, res.Unchanged, res.Skipped)
	return nil
}
