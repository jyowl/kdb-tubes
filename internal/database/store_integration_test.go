package database

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"mini-notes/internal/notes"
)

func TestStorePersistsAcrossReopen(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	path := filepath.Join(t.TempDir(), "notes.db")
	db, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	store := notes.NewStore(db)
	if err := store.Create(ctx, "Jova", "Catatan 'Go' 100% selesai"); err != nil {
		_ = db.Close()
		t.Fatal(err)
	}
	if err := store.Create(ctx, "Nara", "Catatan kedua"); err != nil {
		_ = db.Close()
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store = notes.NewStore(db)
	items, err := store.List(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0].Author != "Nara" {
		t.Fatalf("order/persistence: %+v", items)
	}
	items, err = store.List(ctx, "%")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Author != "Jova" {
		t.Fatal("literal substring search failed")
	}
	items, err = store.List(ctx, "'Go'")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatal("parameterized quote search failed")
	}
}
