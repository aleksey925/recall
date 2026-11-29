package library

import (
	"bytes"
	"context"
	"embed"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/aleksey925/recall/internal/csvio"
	"github.com/aleksey925/recall/internal/store"
)

//go:embed all:data
var embedded embed.FS

type file struct {
	key, name, lang, translation string
	data                         []byte
}

func Sync(ctx context.Context, st *store.Store, extraDir string, users []string) error {
	builtIn, err := fs.Sub(embedded, "data")
	if err != nil {
		return fmt.Errorf("open the embedded library: %w", err)
	}
	sources := []fs.FS{builtIn}
	if extraDir != "" {
		sources = append(sources, os.DirFS(extraDir))
	}
	return syncSources(ctx, st, sources, users)
}

func syncSources(ctx context.Context, st *store.Store, sources []fs.FS, users []string) error {
	var files []file
	for _, src := range sources {
		found, findErr := collect(src)
		if findErr != nil {
			return findErr
		}
		files = append(files, found...)
	}
	for _, f := range files {
		if syncErr := syncFile(ctx, st, f); syncErr != nil {
			log.Printf("[WARN] library: skip %s: %v", f.key, syncErr)
		}
	}
	for _, name := range users {
		if seedErr := seed(ctx, st, name); seedErr != nil {
			return fmt.Errorf("give the library to %s: %w", name, seedErr)
		}
	}
	return nil
}

func seed(ctx context.Context, st *store.Store, user string) error {
	return st.Tx(ctx, func(tx *store.Tx) error {
		res, err := tx.SeedLibrary(user)
		if err == nil && (res.Categories > 0 || res.Words > 0 || res.Updated > 0) {
			log.Printf("[INFO] library: %s got %d categories, %d words, %d words updated", user, res.Categories, res.Words, res.Updated)
		}
		return err
	})
}

func collect(src fs.FS) ([]file, error) {
	var res []file
	err := fs.WalkDir(src, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		parts := strings.Split(name, "/")
		if entry.IsDir() || !strings.EqualFold(path.Ext(name), ".csv") || len(parts) != 3 {
			return nil
		}
		data, readErr := fs.ReadFile(src, name)
		if readErr != nil {
			return readErr
		}
		base := parts[2]
		res = append(res, file{key: name, name: strings.TrimSuffix(base, path.Ext(base)), lang: parts[0], translation: parts[1], data: data})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read the library: %w", err)
	}
	slices.SortFunc(res, func(a, b file) int { return strings.Compare(a.key, b.key) })
	return res, nil
}

func syncFile(ctx context.Context, st *store.Store, f file) error {
	lang, err := store.CleanLang(f.lang)
	if err != nil {
		return err
	}
	translation, err := store.CleanLang(f.translation)
	if err != nil {
		return err
	}
	name, err := store.CleanName(f.name)
	if err != nil {
		return err
	}
	table, err := csvio.Read(bytes.NewReader(f.data))
	if err != nil {
		return err
	}
	fields := make([]store.WordFields, 0, len(table.Rows))
	for _, row := range table.Rows {
		if row.Problem != "" {
			return fmt.Errorf("line %d: %s", row.Line, row.Problem)
		}
		examples := make([]store.Example, 0, len(row.Examples))
		for _, ex := range row.Examples {
			examples = append(examples, store.Example{Text: ex.Text, Translation: ex.Translation})
		}
		cleaned, cleanErr := store.CleanWord(store.WordFields{Term: row.Term, Transcription: row.Transcription,
			Translation: row.Translation, Examples: examples})
		if cleanErr != nil {
			return fmt.Errorf("line %d: %w", row.Line, cleanErr)
		}
		fields = append(fields, cleaned)
	}
	return st.Tx(ctx, func(tx *store.Tx) error {
		res, syncErr := tx.SyncLibrary(f.key, name, lang, translation, fields)
		if syncErr == nil && (res.Added > 0 || res.Updated > 0) {
			log.Printf("[INFO] library: %s: %d added, %d updated", f.key, res.Added, res.Updated)
		}
		return syncErr
	})
}
