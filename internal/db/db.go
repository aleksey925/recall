package db

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	_ "modernc.org/sqlite"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

const readConns = 4

var pragmas = []string{
	"journal_mode(WAL)",
	"busy_timeout(5000)",
	"foreign_keys(1)",
	"synchronous(NORMAL)",
	"temp_store(MEMORY)",
}

type DB struct {
	W    *sql.DB
	R    *sql.DB
	path string
}

func Open(ctx context.Context, path string) (*DB, error) {
	w, err := sql.Open("sqlite", dsn(path, "_txlock=immediate"))
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	w.SetMaxOpenConns(1)
	if err = w.PingContext(ctx); err != nil {
		_ = w.Close()
		return nil, fmt.Errorf("open %s: %w", path, err)
	}

	d := &DB{W: w, path: path}
	if err = d.migrate(ctx); err != nil {
		_ = w.Close()
		return nil, err
	}

	r, err := sql.Open("sqlite", dsn(path, "_pragma=query_only(1)"))
	if err != nil {
		_ = w.Close()
		return nil, fmt.Errorf("open %s for reading: %w", path, err)
	}
	r.SetMaxOpenConns(readConns)
	d.R = r
	return d, nil
}

func dsn(path string, extra ...string) string {
	params := make([]string, 0, len(pragmas)+len(extra))
	for _, p := range pragmas {
		params = append(params, "_pragma="+url.QueryEscape(p))
	}
	params = append(params, extra...)
	return "file:" + path + "?" + strings.Join(params, "&")
}

func (d *DB) Path() string { return d.path }

func (d *DB) Close(ctx context.Context) error {
	var errs []error
	if _, err := d.W.ExecContext(ctx, "PRAGMA optimize"); err != nil {
		errs = append(errs, fmt.Errorf("optimize: %w", err))
	}
	if _, err := d.W.ExecContext(ctx, "PRAGMA wal_checkpoint(TRUNCATE)"); err != nil {
		errs = append(errs, fmt.Errorf("checkpoint: %w", err))
	}
	if d.R != nil {
		errs = append(errs, d.R.Close())
	}
	errs = append(errs, d.W.Close())
	return errors.Join(errs...)
}

func (d *DB) Optimize(ctx context.Context) error {
	if _, err := d.W.ExecContext(ctx, "PRAGMA optimize"); err != nil {
		return fmt.Errorf("optimize: %w", err)
	}
	return nil
}

func (d *DB) Backup(ctx context.Context, to string) error {
	if _, err := os.Stat(to); err == nil {
		return fmt.Errorf("backup: %s already exists", to)
	}
	if _, err := d.W.ExecContext(ctx, "VACUUM INTO ?", to); err != nil {
		return fmt.Errorf("backup into %s: %w", to, err)
	}
	return nil
}

type migration struct {
	version int
	name    string
	sql     string
}

func migrations() ([]migration, error) {
	entries, err := fs.ReadDir(migrationFiles, "migrations")
	if err != nil {
		return nil, fmt.Errorf("read migrations: %w", err)
	}
	res := make([]migration, 0, len(entries))
	for _, entry := range entries {
		num, _, found := strings.Cut(entry.Name(), "_")
		version, convErr := strconv.Atoi(num)
		if !found || convErr != nil {
			return nil, fmt.Errorf("migration %s: name must start with a number and an underscore", entry.Name())
		}
		data, readErr := migrationFiles.ReadFile("migrations/" + entry.Name())
		if readErr != nil {
			return nil, fmt.Errorf("read migration %s: %w", entry.Name(), readErr)
		}
		res = append(res, migration{version: version, name: entry.Name(), sql: string(data)})
	}
	slices.SortFunc(res, func(a, b migration) int { return a.version - b.version })
	for i, m := range res {
		if m.version != i+1 {
			return nil, fmt.Errorf("migration %s: expected number %d", m.name, i+1)
		}
	}
	return res, nil
}

func (d *DB) migrate(ctx context.Context) error {
	all, err := migrations()
	if err != nil {
		return err
	}
	return d.migrateWith(ctx, all)
}

func (d *DB) migrateWith(ctx context.Context, all []migration) error {
	var current int
	var err error
	if err = d.W.QueryRowContext(ctx, "PRAGMA user_version").Scan(&current); err != nil {
		return fmt.Errorf("read schema version: %w", err)
	}
	if current > len(all) {
		return fmt.Errorf("the database has schema version %d, newer than this binary knows (%d)", current, len(all))
	}
	pending := all[current:]
	if len(pending) == 0 {
		return nil
	}
	if current > 0 {
		copyPath := fmt.Sprintf("%s.pre-%d", d.path, pending[0].version)
		_ = os.Remove(copyPath)
		if err = d.Backup(ctx, copyPath); err != nil {
			return fmt.Errorf("copy the database before migrating: %w", err)
		}
		log.Printf("[INFO] copied the database to %s before migrating", filepath.Base(copyPath))
	}
	for _, m := range pending {
		if err := d.apply(ctx, m); err != nil {
			return err
		}
		log.Printf("[INFO] applied migration %s", m.name)
	}
	return nil
}

func (d *DB) apply(ctx context.Context, m migration) error {
	tx, err := d.W.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("migration %s: %w", m.name, err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err = tx.ExecContext(ctx, m.sql); err != nil {
		return fmt.Errorf("migration %s: %w", m.name, err)
	}
	if _, err = tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", m.version)); err != nil {
		return fmt.Errorf("migration %s: set version: %w", m.name, err)
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("migration %s: commit: %w", m.name, err)
	}
	return nil
}
