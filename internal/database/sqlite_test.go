package database

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPersistenceAndBootstrap(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	path := filepath.Join(t.TempDir(), "folder spasi & tanda", "notes.db")
	db, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	// Tanda petik disimpan sebagai data lewat parameter, bukan digabung ke SQL.
	content := "Catatan Jova: 'belajar Go'"
	if _, err := db.ExecContext(ctx,
		"INSERT INTO notes (author, content) VALUES (?, ?)", "Jova", content); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	// Bootstrap ulang tidak menghapus data yang sudah ada.
	reopened, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	var got, created string
	if err := reopened.QueryRowContext(ctx,
		"SELECT content, created_at FROM notes WHERE author = ?", "Jova").Scan(&got, &created); err != nil {
		t.Fatal(err)
	}
	if got != content {
		t.Fatalf("content = %q, want %q", got, content)
	}
	if _, err := time.Parse(time.RFC3339Nano, created); err != nil {
		t.Fatalf("timestamp UTC tidak valid: %q: %v", created, err)
	}
	var timeout, foreignKeys int
	if err := reopened.QueryRowContext(ctx, "PRAGMA busy_timeout").Scan(&timeout); err != nil {
		t.Fatal(err)
	}
	if err := reopened.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&foreignKeys); err != nil {
		t.Fatal(err)
	}
	if timeout != 5000 || foreignKeys != 1 {
		t.Fatalf("busy_timeout=%d foreign_keys=%d", timeout, foreignKeys)
	}
}

func TestNoteConstraints(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	db, err := Open(ctx, filepath.Join(t.TempDir(), "notes.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	tests := []struct {
		name    string
		author  string
		content string
		valid   bool
	}{
		{"normal", "Jova", "Halo", true},
		{"unicode boundary", strings.Repeat("界", 40), strings.Repeat("界", 280), true},
		{"empty author", "", "Halo", false},
		{"spaces", "Jova", "   ", false},
		{"long author", strings.Repeat("a", 41), "Halo", false},
		{"long content", "Jova", strings.Repeat("a", 281), false},
		{"null byte", "Jova", "halo\x00dunia", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := db.ExecContext(ctx,
				"INSERT INTO notes (author, content) VALUES (?, ?)", tt.author, tt.content)
			if (err == nil) != tt.valid {
				t.Fatalf("valid=%v, error=%v", tt.valid, err)
			}
		})
	}
}
