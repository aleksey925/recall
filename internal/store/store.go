package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/aleksey925/recall/internal/db"
)

var (
	ErrNotFound     = errors.New("not found")
	ErrNotOwner     = errors.New("not the owner")
	ErrNameTaken    = errors.New("name taken")
	ErrLangLocked   = errors.New("language of a category with words cannot change")
	ErrLangMismatch = errors.New("languages differ")
	ErrHasShared    = errors.New("the user has shared categories")
)

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string { return e.Field + ": " + e.Message }

func invalid(field, message string) error { return &ValidationError{Field: field, Message: message} }

type Store struct {
	db  *db.DB
	now func() time.Time
}

func New(d *db.DB) *Store {
	return &Store{db: d, now: time.Now}
}

func (s *Store) SetClock(now func() time.Time) { s.now = now }

func (s *Store) DB() *db.DB { return s.db }

type Tx struct {
	ctx context.Context
	tx  *sql.Tx
	rev int64
	now int64
}

func (tx *Tx) Rev() int64 { return tx.rev }

func (tx *Tx) Now() int64 { return tx.now }

func (s *Store) Tx(ctx context.Context, fn func(*Tx) error) error {
	sqlTx, err := s.db.W.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer func() { _ = sqlTx.Rollback() }()

	tx := &Tx{ctx: ctx, tx: sqlTx, now: s.now().Unix()}
	if err = sqlTx.QueryRowContext(ctx,
		"UPDATE meta SET value = value + 1 WHERE key = 'rev' RETURNING value").Scan(&tx.rev); err != nil {
		return fmt.Errorf("next rev: %w", err)
	}
	if fnErr := fn(tx); fnErr != nil {
		return fnErr
	}
	if err = sqlTx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

func (s *Store) read(ctx context.Context, fn func(*sql.Tx) error) error {
	sqlTx, err := s.db.R.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return fmt.Errorf("begin read: %w", err)
	}
	defer func() { _ = sqlTx.Rollback() }()
	return fn(sqlTx)
}

func (tx *Tx) exec(query string, args ...any) (sql.Result, error) {
	res, err := tx.tx.ExecContext(tx.ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("exec: %w", err)
	}
	return res, nil
}

func (tx *Tx) queryRow(query string, args ...any) *sql.Row {
	return tx.tx.QueryRowContext(tx.ctx, query, args...)
}

func (tx *Tx) query(query string, args ...any) (*sql.Rows, error) {
	rows, err := tx.tx.QueryContext(tx.ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query: %w", err)
	}
	return rows, nil
}

func newID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	h := hex.EncodeToString(b[:])
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]
}

func (s *Store) Rev(ctx context.Context) (int64, error) {
	var rev int64
	if err := s.db.R.QueryRowContext(ctx, "SELECT value FROM meta WHERE key = 'rev'").Scan(&rev); err != nil {
		return 0, fmt.Errorf("read rev: %w", err)
	}
	return rev, nil
}
