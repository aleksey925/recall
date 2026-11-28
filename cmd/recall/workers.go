package main

import (
	"context"
	"log"
	"path/filepath"
	"time"

	"github.com/aleksey925/recall/internal/db"
	"github.com/aleksey925/recall/internal/store"
)

const maintenanceEvery = 24 * time.Hour

func every(ctx context.Context, period time.Duration, now bool, job func(context.Context)) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)
		if now {
			job(ctx)
		}
		ticker := time.NewTicker(period)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				job(ctx)
			}
		}
	}()
	return done
}

func maintain(st *store.Store) func(context.Context) {
	return func(ctx context.Context) {
		stats, err := st.Cleanup(ctx)
		if err != nil {
			log.Printf("[ERROR] daily cleanup: %v", err)
			return
		}
		log.Printf("[INFO] daily cleanup: %+v", stats)
		if err = st.DB().Optimize(ctx); err != nil {
			log.Printf("[ERROR] %v", err)
		}
	}
}

func backup(d *db.DB, dir string, keep int) func(context.Context) {
	return func(ctx context.Context) {
		path, err := d.BackupRotate(ctx, dir, keep, time.Now())
		if err != nil {
			log.Printf("[ERROR] backup: %v", err)
			return
		}
		log.Printf("[INFO] backup written to %s", path)
	}
}

func startWorkers(ctx context.Context, opts *serveOptions, st *store.Store) []<-chan struct{} {
	done := []<-chan struct{}{every(ctx, maintenanceEvery, true, maintain(st))}
	if opts.Backup.Every > 0 {
		dir := filepath.Join(opts.DataDir, "backups")
		done = append(done, every(ctx, opts.Backup.Every, false, backup(st.DB(), dir, opts.Backup.Keep)))
	}
	return done
}
