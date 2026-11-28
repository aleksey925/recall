package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/aleksey925/recall/internal/db"
	"github.com/aleksey925/recall/internal/store"
)

const dbFile = "recall.db"

func openData(ctx context.Context, dataDir string) (*db.DB, error) {
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return nil, fmt.Errorf("create the data directory: %w", err)
	}
	d, err := db.Open(ctx, filepath.Join(dataDir, dbFile))
	if err != nil {
		return nil, fmt.Errorf("open the database: %w", err)
	}
	return d, nil
}

func report(errOut io.Writer, name string, err error) int {
	if err == nil {
		return 0
	}
	_, _ = fmt.Fprintf(errOut, "recall %s: %v\n", name, err)
	return 1
}

func runBackup(opts *backupOptions) error {
	ctx := context.Background()
	path := filepath.Join(opts.DataDir, dbFile)
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("no database at %s: %w", path, err)
	}
	d, err := openData(ctx, opts.DataDir)
	if err != nil {
		return err
	}
	defer func() { _ = d.Close(ctx) }()
	return d.Backup(ctx, opts.To)
}

func runPurgeUser(opts *purgeUserOptions, out io.Writer) error {
	ctx := context.Background()
	d, err := openData(ctx, opts.DataDir)
	if err != nil {
		return err
	}
	defer func() { _ = d.Close(ctx) }()
	err = store.New(d).PurgeUser(ctx, opts.Args.Name)
	if errors.Is(err, store.ErrHasShared) {
		return errors.New("the user shares categories with others; giving their learners copies is not supported yet")
	}
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintf(out, "erased every word, category and answer of %s\n", opts.Args.Name)
	return nil
}
