// Package notes mengelola catatan menggunakan query berparameter.
package notes

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type Note struct {
	ID        int64
	Author    string
	Content   string
	CreatedAt time.Time
}

type Store struct{ db *sql.DB }

func NewStore(db *sql.DB) *Store { return &Store{db: db} }

func (s *Store) Create(ctx context.Context, author, content string) error {
	_, err := s.db.ExecContext(ctx,
		"INSERT INTO notes (author, content) VALUES (?, ?)", author, content)
	return err
}

// List mencari substring literal, sehingga % dan _ tidak menjadi wildcard.
// lower() bawaan SQLite melakukan case folding untuk ASCII, bukan seluruh Unicode.
func (s *Store) List(ctx context.Context, query string) ([]Note, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, author, content, created_at FROM notes
		WHERE instr(lower(content), lower(?)) > 0
		ORDER BY created_at DESC, id DESC LIMIT 20`, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []Note{}
	for rows.Next() {
		var n Note
		var timestamp string
		if err := rows.Scan(&n.ID, &n.Author, &n.Content, &timestamp); err != nil {
			return nil, err
		}
		n.CreatedAt, err = time.Parse(time.RFC3339Nano, timestamp)
		if err != nil {
			return nil, fmt.Errorf("waktu catatan %d tidak valid: %w", n.ID, err)
		}
		result = append(result, n)
	}
	return result, rows.Err()
}
