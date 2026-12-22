// Package config membaca konfigurasi aplikasi dari environment.
package config

import (
	"os"
	"strings"
)

type Config struct {
	DBPath   string
	HTTPAddr string
}

func Load() Config {
	path := strings.TrimSpace(os.Getenv("DB_PATH"))
	if path == "" {
		path = "./data/mini-notes.db"
	}
	addr := strings.TrimSpace(os.Getenv("HTTP_ADDR"))
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	return Config{DBPath: path, HTTPAddr: addr}
}
