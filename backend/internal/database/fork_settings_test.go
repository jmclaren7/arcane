package database

import (
	"testing"

	"github.com/go-openapi/testify/v2/require"
)

func TestCarryForkIncludeModeSettings(t *testing.T) {
	ctx := t.Context()
	rawDB, _ := newSQLiteSQLDB(t, t.TempDir(), "fork-settings.db")
	require.NoError(t, migrateDatabase(ctx, rawDB, dbProviderSQLite, MigrationOptions{}, latestMigrationVersion))

	for key, value := range map[string]string{
		"autoUpdateIncludeMode": "true",
		"autoHealIncludeMode":   "false",
		"autoHealMode":          "exclude",
	} {
		_, err := rawDB.ExecContext(ctx, "INSERT INTO settings (key, value) VALUES (?, ?)", key, value)
		require.NoError(t, err)
	}

	require.NoError(t, carryForkIncludeModeSettings(ctx, rawDB, dbProviderSQLite))
	require.NoError(t, carryForkIncludeModeSettings(ctx, rawDB, dbProviderSQLite))

	settingValue := func(key string) (string, bool) {
		var value string
		err := rawDB.QueryRowContext(ctx, "SELECT value FROM settings WHERE key = ?", key).Scan(&value)
		return value, err == nil
	}
	value, ok := settingValue("autoUpdateMode")
	require.True(t, ok)
	require.Equal(t, "include", value)
	value, ok = settingValue("autoHealMode")
	require.True(t, ok)
	require.Equal(t, "exclude", value)
	for key := range forkIncludeModeSettings {
		_, ok = settingValue(key)
		require.False(t, ok, key)
	}
}
