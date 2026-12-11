package sqlite

import (
	"context"
	"fmt"
)

// BackupTo writes a consistent, compacted copy of the whole database to
// path, which must not exist yet (SQLite's VACUUM INTO). It runs on the
// writer connection so it sees every committed write; khata entries wait
// for it, which takes well under a second for a shop's data.
func (db *DB) BackupTo(ctx context.Context, path string) error {
	if _, err := db.write.ExecContext(ctx, "VACUUM INTO ?", path); err != nil {
		return fmt.Errorf("vacuum into backup: %w", err)
	}
	return nil
}
