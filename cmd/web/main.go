// web menjalankan aplikasi Mini Notes dengan penyimpanan SQLite persisten.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"mini-notes/internal/config"
	"mini-notes/internal/database"
	"mini-notes/internal/notes"
	"mini-notes/internal/webapp"
)

func run() error {
	cfg := config.Load()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	db, err := database.Open(ctx, cfg.DBPath)
	cancel()
	if err != nil {
		return err
	}
	defer db.Close()
	handler, err := webapp.New(notes.NewStore(db), "web/templates/index.html", "web/static")
	if err != nil {
		return err
	}
	server := &http.Server{Addr: cfg.HTTPAddr, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16 * 1024}
	stop, stopCancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopCancel()
	serverResult := make(chan error, 1)
	go func() { serverResult <- server.ListenAndServe() }()
	log.Printf("Mini Notes: http://%s | SQLite: %s", cfg.HTTPAddr, cfg.DBPath)
	select {
	case err := <-serverResult:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-stop.Done():
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			_ = server.Close()
			return err
		}
		return nil
	}
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
