// Command seed loads a product CSV into a desktop data folder, as the
// store's owner, for development, demos and screenshots. With -khata it
// also sets up demo people and a month of khata entries (khata.go). Never
// used by the shipped app.
//
//	go run ./scripts/seed -data C:\scratch\pks scripts/seed/products-sample.csv
//	go run ./scripts/seed -data C:\scratch\pks -khata scripts/seed/products-sample.csv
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
	khata := flag.Bool("khata", false, "also add demo people, customers and entries")
	flag.Parse()
	if err := run(context.Background(), *data, *khata, flag.Args()); err != nil {
		fmt.Fprintln(os.Stderr, "seed:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, dir string, khata bool, files []string) (err error) {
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
	owner := auth.Actor{Person: id.Owner, Role: auth.RoleOwner}
	if err := seedCategories(ctx, cat, owner); err != nil {
		return fmt.Errorf("categories: %w", err)
	}
	res, err := cat.Import(ctx, owner, string(text))
	if err != nil {
		return fmt.Errorf("import: %w", err)
	}
	fmt.Printf("imported: %d new, %d updated, %d unchanged, %d skipped\n", res.New, res.Updated, res.Unchanged, res.Skipped)
	if !khata {
		return nil
	}
	return seedKhata(ctx, db, id)
}

// sampleCategories are the categories the sample products sit in.
var sampleCategories = []struct {
	name, mr string
	subs     [][2]string
}{
	{"Grocery", "किराणा", [][2]string{{"Rice", "तांदूळ"}, {"Dal", "डाळ"}, {"Oil", "तेल"}, {"Salt and sugar", "मीठ आणि साखर"}}},
	{"Snacks", "खाऊ", nil},
	{"Household", "घरगुती", nil},
}

// seedCategories adds the sample categories to a shop that has none.
func seedCategories(ctx context.Context, cat *catalog.Catalog, owner auth.Actor) error {
	if len(cat.Tree().Nodes()) > 0 {
		return nil
	}
	for _, c := range sampleCategories {
		top, err := cat.SaveCategory(ctx, owner, ids.CategoryID{}, catalog.CategoryInput{Name: c.name, NameMr: c.mr})
		if err != nil {
			return err
		}
		for _, s := range c.subs {
			if _, err := cat.SaveCategory(ctx, owner, ids.CategoryID{}, catalog.CategoryInput{Parent: top.ID, Name: s[0], NameMr: s[1]}); err != nil {
				return err
			}
		}
	}
	return nil
}
