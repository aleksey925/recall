package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

type Image struct {
	Mime string
	Data []byte
}

func (tx *Tx) CreateImage(user, mime string, data []byte) (int64, error) {
	var id int64
	if err := tx.queryRow("INSERT INTO images (owner, mime, data, created_at) VALUES (?, ?, ?, ?) RETURNING id",
		user, mime, data, tx.now).Scan(&id); err != nil {
		return 0, fmt.Errorf("insert image: %w", err)
	}
	return id, nil
}

func (s *Store) Image(ctx context.Context, user string, id int64) (Image, error) {
	var img Image
	err := s.db.R.QueryRowContext(ctx, "SELECT mime, data FROM images WHERE id = ? AND owner = ?", id, user).Scan(&img.Mime, &img.Data)
	if errors.Is(err, sql.ErrNoRows) {
		return Image{}, ErrNotFound
	}
	if err != nil {
		return Image{}, fmt.Errorf("read image: %w", err)
	}
	return img, nil
}
