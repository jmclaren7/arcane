package database

import (
	"context"
	"database/sql"
	"fmt"
)

// Fork-only carry-over (jmclaren7/arcane, superseded change #12). The fork stored
// include mode as boolean autoUpdateIncludeMode/autoHealIncludeMode settings;
// upstream's autoUpdateMode/autoHealMode select replaced them. Without this the
// old rows are pruned and an include list silently becomes an exclusion list.
const (
	forkCarryIncludeModeSQL = `INSERT INTO settings (key, value)
SELECT ?, 'include' FROM settings WHERE key = ? AND LOWER(value) = 'true'
ON CONFLICT (key) DO UPDATE SET value = excluded.value`
	forkDropIncludeModeSQL = "DELETE FROM settings WHERE key = ?"
)

var forkIncludeModeSettings = map[string]string{
	"autoUpdateIncludeMode": "autoUpdateMode",
	"autoHealIncludeMode":   "autoHealMode",
}

// carryForkIncludeModeSettings converts the fork's include-mode booleans into
// upstream's mode settings and removes them. It is a no-op once they are gone.
func carryForkIncludeModeSettings(ctx context.Context, db *sql.DB, dbProvider string) error {
	carrySQL, dropSQL := forkCarryIncludeModeSQL, forkDropIncludeModeSQL
	if dbProvider == dbProviderPostgres {
		carrySQL = `INSERT INTO settings (key, value)
SELECT $1, 'include' FROM settings WHERE key = $2 AND LOWER(value) = 'true'
ON CONFLICT (key) DO UPDATE SET value = excluded.value`
		dropSQL = "DELETE FROM settings WHERE key = $1"
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin include-mode carry-over: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	for oldKey, newKey := range forkIncludeModeSettings {
		if _, err = tx.ExecContext(ctx, carrySQL, newKey, oldKey); err != nil {
			return fmt.Errorf("failed to carry %s into %s: %w", oldKey, newKey, err)
		}
		if _, err = tx.ExecContext(ctx, dropSQL, oldKey); err != nil {
			return fmt.Errorf("failed to remove %s: %w", oldKey, err)
		}
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit include-mode carry-over: %w", err)
	}
	return nil
}
