package db

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func openTemp(t *testing.T) *DB {
	t.Helper()
	d, err := Open(context.Background(), filepath.Join(t.TempDir(), "recall.db"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = d.Close(context.Background()) })
	return d
}

func userVersion(t *testing.T, d *DB) int {
	t.Helper()
	var v int
	require.NoError(t, d.W.QueryRowContext(context.Background(), "PRAGMA user_version").Scan(&v))
	return v
}

type pragmaValues struct {
	JournalMode string
	BusyTimeout int
	ForeignKeys int
	Synchronous int
	TempStore   int
	QueryOnly   int
}

func readPragmas(t *testing.T, conn interface {
	QueryRowContext(ctx context.Context, query string, args ...any) rowScanner
}) pragmaValues {
	t.Helper()
	var p pragmaValues
	ctx := context.Background()
	require.NoError(t, conn.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&p.JournalMode))
	require.NoError(t, conn.QueryRowContext(ctx, "PRAGMA busy_timeout").Scan(&p.BusyTimeout))
	require.NoError(t, conn.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&p.ForeignKeys))
	require.NoError(t, conn.QueryRowContext(ctx, "PRAGMA synchronous").Scan(&p.Synchronous))
	require.NoError(t, conn.QueryRowContext(ctx, "PRAGMA temp_store").Scan(&p.TempStore))
	require.NoError(t, conn.QueryRowContext(ctx, "PRAGMA query_only").Scan(&p.QueryOnly))
	return p
}

func TestPragmasOnEveryConnection(t *testing.T) {
	// arrange
	d := openTemp(t)
	ctx := context.Background()
	want := pragmaValues{JournalMode: "wal", BusyTimeout: 5000, ForeignKeys: 1, Synchronous: 1, TempStore: 2}

	// act
	writer, err := d.W.Conn(ctx)
	require.NoError(t, err)
	defer writer.Close()
	readers := make([]pragmaValues, 0, readConns)
	conns := make([]*sql.Conn, 0, readConns)
	for range readConns {
		conn, connErr := d.R.Conn(ctx)
		require.NoError(t, connErr)
		conns = append(conns, conn)
		readers = append(readers, readPragmas(t, sqlConn{conn}))
	}
	for _, conn := range conns {
		require.NoError(t, conn.Close())
	}

	// assert
	assert.Equal(t, want, readPragmas(t, sqlConn{writer}))
	wantReader := want
	wantReader.QueryOnly = 1
	for _, got := range readers {
		assert.Equal(t, wantReader, got)
	}
	assert.Equal(t, 1, d.W.Stats().MaxOpenConnections)
	assert.Equal(t, readConns, d.R.Stats().MaxOpenConnections)
}

func TestReaderRefusesWrites(t *testing.T) {
	// arrange
	d := openTemp(t)

	// act
	_, err := d.R.ExecContext(context.Background(), "UPDATE meta SET value = 5 WHERE key = 'rev'")

	// assert
	require.Error(t, err)
}

func TestMigrateFromScratch(t *testing.T) {
	// act
	d := openTemp(t)

	// assert
	all, err := migrations()
	require.NoError(t, err)
	assert.Equal(t, len(all), userVersion(t, d))
	rows, err := d.R.QueryContext(context.Background(), "SELECT key, value FROM meta ORDER BY key")
	require.NoError(t, err)
	defer rows.Close()
	meta := map[string]int{}
	for rows.Next() {
		var key string
		var value int
		require.NoError(t, rows.Scan(&key, &value))
		meta[key] = value
	}
	assert.Equal(t, map[string]int{"rev": 0, "min_rev": 0}, meta)
}

func TestReopenChangesNothing(t *testing.T) {
	// arrange
	dir := t.TempDir()
	path := filepath.Join(dir, "recall.db")
	first, err := Open(context.Background(), path)
	require.NoError(t, err)
	version := userVersion(t, first)
	require.NoError(t, first.Close(context.Background()))

	// act
	second, err := Open(context.Background(), path)
	require.NoError(t, err)
	defer second.Close(context.Background())

	// assert
	assert.Equal(t, version, userVersion(t, second))
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	var copies []string
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "recall.db.pre-") {
			copies = append(copies, entry.Name())
		}
	}
	assert.Empty(t, copies)
}

func TestMigrationCopiesTheDatabaseFirst(t *testing.T) {
	// arrange
	d := openTemp(t)
	ctx := context.Background()
	all, err := migrations()
	require.NoError(t, err)
	next := migration{version: len(all) + 1, name: "9999_extra.sql", sql: "CREATE TABLE extra (id INTEGER PRIMARY KEY);"}

	// act
	err = d.migrateWith(ctx, append(all, next))

	// assert
	require.NoError(t, err)
	assert.Equal(t, next.version, userVersion(t, d))
	_, statErr := os.Stat(fmt.Sprintf("%s.pre-%d", d.path, next.version))
	require.NoError(t, statErr)
}

func TestNewerSchemaIsRefused(t *testing.T) {
	// arrange
	d := openTemp(t)
	_, err := d.W.ExecContext(context.Background(), "PRAGMA user_version = 99")
	require.NoError(t, err)

	// act
	err = d.migrate(context.Background())

	// assert
	require.ErrorContains(t, err, "newer than this binary")
}

func TestNativeLangIsDroppedAndTheSettingsStay(t *testing.T) {
	// arrange
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "recall.db")
	w, err := sql.Open("sqlite", dsn(path, "_txlock=immediate"))
	require.NoError(t, err)
	d := &DB{W: w, path: path}
	defer d.Close(ctx)
	all, err := migrations()
	require.NoError(t, err)
	require.NoError(t, d.migrateWith(ctx, all[:1]))
	_, err = w.ExecContext(ctx, `INSERT INTO user_settings (user_name, native_lang, daily_goal, rev) VALUES ('marina', 'ru', 15, 7)`)
	require.NoError(t, err)

	// act
	err = d.migrateWith(ctx, all[:2])

	// assert
	require.NoError(t, err)
	var columns []string
	rows, err := w.QueryContext(ctx, "SELECT name FROM pragma_table_info('user_settings') ORDER BY cid")
	require.NoError(t, err)
	defer rows.Close()
	for rows.Next() {
		var name string
		require.NoError(t, rows.Scan(&name))
		columns = append(columns, name)
	}
	assert.Equal(t, []string{"user_name", "new_side_first", "review_both_ways", "daily_goal", "mastered_days",
		"show_transcription", "auto_pronounce", "speech_rate", "rev"}, columns)
	var goal, rev int
	require.NoError(t, w.QueryRowContext(ctx, "SELECT daily_goal, rev FROM user_settings WHERE user_name = 'marina'").Scan(&goal, &rev))
	assert.Equal(t, [2]int{15, 7}, [2]int{goal, rev})
}

func TestBackupOpensWithTheData(t *testing.T) {
	// arrange
	d := openTemp(t)
	ctx := context.Background()
	_, err := d.W.ExecContext(ctx, "UPDATE meta SET value = 42 WHERE key = 'rev'")
	require.NoError(t, err)
	to := filepath.Join(t.TempDir(), "copy.db")

	// act
	require.NoError(t, d.Backup(ctx, to))

	// assert
	copied, err := Open(ctx, to)
	require.NoError(t, err)
	defer copied.Close(ctx)
	var rev int
	require.NoError(t, copied.R.QueryRowContext(ctx, "SELECT value FROM meta WHERE key = 'rev'").Scan(&rev))
	assert.Equal(t, 42, rev)
}

func TestBackupRefusesExistingFile(t *testing.T) {
	// arrange
	d := openTemp(t)
	to := filepath.Join(t.TempDir(), "copy.db")
	require.NoError(t, os.WriteFile(to, []byte("x"), 0o600))

	// act
	err := d.Backup(context.Background(), to)

	// assert
	require.ErrorContains(t, err, "already exists")
}

func TestBackupRotateKeepsTheNewest(t *testing.T) {
	// arrange
	d := openTemp(t)
	dir := filepath.Join(t.TempDir(), "backups")
	start := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)

	// act
	var made []string
	for i := range 4 {
		path, err := d.BackupRotate(context.Background(), dir, 2, start.Add(time.Duration(i)*time.Hour))
		require.NoError(t, err)
		made = append(made, filepath.Base(path))
	}

	// assert
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	assert.Equal(t, made[2:], names)
}

type rowScanner interface{ Scan(dest ...any) error }

type sqlConn struct{ conn *sql.Conn }

func (c sqlConn) QueryRowContext(ctx context.Context, query string, args ...any) rowScanner {
	return c.conn.QueryRowContext(ctx, query, args...)
}

func TestNativeLangIsRussianForUsersWhoAreThere(t *testing.T) {
	// arrange
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "recall.db")
	w, err := sql.Open("sqlite", dsn(path, "_txlock=immediate"))
	require.NoError(t, err)
	d := &DB{W: w, path: path}
	defer d.Close(ctx)
	all, err := migrations()
	require.NoError(t, err)
	require.NoError(t, d.migrateWith(ctx, all[:2]))
	_, err = w.ExecContext(ctx, `INSERT INTO user_settings (user_name, rev) VALUES ('marina', 7)`)
	require.NoError(t, err)
	_, err = w.ExecContext(ctx, `INSERT INTO categories (owner, name, name_norm, lang, library_key, created_at, updated_at, rev)
		VALUES (NULL, 'Animals', 'animals', 'el', 'el/Animals.csv', 1, 1, 1), ('marina', 'Mine', 'mine', 'el', NULL, 1, 1, 1)`)
	require.NoError(t, err)
	_, err = w.ExecContext(ctx, `INSERT INTO library_given (user_name, kind, template_id)
		VALUES ('marina', 'category', 1), ('nina', 'category', 1), ('nina', 'word', 5)`)
	require.NoError(t, err)

	// act
	err = d.migrateWith(ctx, all[:3])
	_, insertErr := w.ExecContext(ctx, `INSERT INTO user_settings (user_name, rev) VALUES ('oleg', 8)`)

	// assert
	require.NoError(t, err)
	require.NoError(t, insertErr)
	settings := map[string]string{}
	rows, err := w.QueryContext(ctx, "SELECT user_name, native_lang FROM user_settings")
	require.NoError(t, err)
	defer rows.Close()
	for rows.Next() {
		var name, lang string
		require.NoError(t, rows.Scan(&name, &lang))
		settings[name] = lang
	}
	assert.Equal(t, map[string]string{"marina": "ru", "nina": "ru", "oleg": ""}, settings)
	var categories []string
	catRows, err := w.QueryContext(ctx, "SELECT name, coalesce(library_key, '-'), coalesce(translation_lang, '-') FROM categories ORDER BY id")
	require.NoError(t, err)
	defer catRows.Close()
	for catRows.Next() {
		var name, key, translation string
		require.NoError(t, catRows.Scan(&name, &key, &translation))
		categories = append(categories, name+" "+key+" "+translation)
	}
	assert.Equal(t, []string{"Animals el/ru/Animals.csv ru", "Mine - -"}, categories)
}
