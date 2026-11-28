package db

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	backupPrefix = "recall-"
	backupSuffix = ".db"
	backupStamp  = "20060102-150405"
)

func (d *DB) BackupRotate(ctx context.Context, dir string, keep int, now time.Time) (string, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("create %s: %w", dir, err)
	}
	path := filepath.Join(dir, backupPrefix+now.UTC().Format(backupStamp)+backupSuffix)
	if err := d.Backup(ctx, path); err != nil {
		return "", err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return path, fmt.Errorf("list backups: %w", err)
	}
	var names []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasPrefix(entry.Name(), backupPrefix) && strings.HasSuffix(entry.Name(), backupSuffix) {
			names = append(names, entry.Name())
		}
	}
	slices.Sort(names)
	for len(names) > max(keep, 1) {
		if err = os.Remove(filepath.Join(dir, names[0])); err != nil {
			return path, fmt.Errorf("remove old backup: %w", err)
		}
		names = names[1:]
	}
	return path, nil
}
