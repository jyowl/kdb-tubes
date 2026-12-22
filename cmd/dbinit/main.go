// dbinit menyiapkan database saja; belum menjalankan HTTP server.
package main

import (
	"context"
	"log"
	"time"

	"mini-notes/internal/config"
	"mini-notes/internal/database"
)

func main() {
	cfg := config.Load()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	db, err := database.Open(ctx, cfg.DBPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	log.Printf("Database siap: %s; tabel notes tersedia", cfg.DBPath)
}
