// Package database membuka SQLite dan menyiapkan skema awal Mini Notes.
package database

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schema string

// Open membuat direktori dan database jika belum ada. Pemanggil harus menutup DB.
// Path adalah file lokal, bukan URL koneksi atau database in-memory.
func Open(ctx context.Context, path string) (*sql.DB, error) {
	if strings.TrimSpace(path) == "" || path == ":memory:" {
		return nil, fmt.Errorf("DB_PATH harus berupa lokasi file database")
	}
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve DB_PATH: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(absPath), 0700); err != nil {
		return nil, fmt.Errorf("buat folder database: %w", err)
	}

	// URI di-escape agar spasi dan karakter khusus pada path tidak menjadi opsi DSN.
	uri := url.URL{Scheme: "file", Path: filepath.ToSlash(absPath)}
	options := url.Values{}
	// Driver menerapkan pragma ini setiap kali membuka koneksi baru.
	options.Add("_pragma", "busy_timeout(5000)")
	options.Add("_pragma", "foreign_keys(1)")
	uri.RawQuery = options.Encode()
	db, err := sql.Open("sqlite", uri.String())
	if err != nil {
		return nil, fmt.Errorf("buka SQLite: %w", err)
	}
	// Satu koneksi cukup untuk aplikasi lab kecil dan mengurangi konflik penulisan.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	fail := func(err error) (*sql.DB, error) {
		_ = db.Close()
		return nil, err
	}
	if err := db.PingContext(ctx); err != nil {
		return fail(fmt.Errorf("hubungkan SQLite: %w", err))
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fail(fmt.Errorf("mulai bootstrap: %w", err))
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, schema); err != nil {
		_ = tx.Rollback()
		return fail(fmt.Errorf("siapkan skema: %w", err))
	}
	if err := tx.Commit(); err != nil {
		return fail(fmt.Errorf("simpan skema: %w", err))
	}
	return db, nil
}
