// Package webapp menyediakan halaman dan form Mini Notes.
package webapp

import (
	"bytes"
	"context"
	"errors"
	"html/template"
	"log"
	"mime"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"mini-notes/internal/notes"
)

type Repository interface {
	Create(context.Context, string, string) error
	List(context.Context, string) ([]notes.Note, error)
}

type noteView struct {
	ID                                              int64
	Author, Initial, Content, DateTime, DisplayTime string
}

type page struct {
	Notes                                  []noteView
	Query, Author, Content, Message, Error string
}

type app struct {
	store Repository
	tmpl  *template.Template
}

// New menggunakan file template dan direktori static saja; folder database tidak disajikan.
func New(store Repository, templatePath, staticDir string) (http.Handler, error) {
	tmpl, err := template.ParseFiles(templatePath)
	if err != nil {
		return nil, err
	}
	a := &app{store: store, tmpl: tmpl}
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir(staticDir))))
	mux.HandleFunc("GET /{$}", a.home)
	mux.HandleFunc("POST /notes", a.create)
	protected := http.NewCrossOriginProtection().Handler(mux)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "same-origin")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self'; script-src 'self'; img-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
		w.Header().Set("Cache-Control", "no-store")
		protected.ServeHTTP(w, r)
	}), nil
}

func validText(s string, max int) bool {
	return utf8.ValidString(s) && strings.TrimSpace(s) != "" && utf8.RuneCountInString(s) <= max && !strings.ContainsRune(s, 0)
}

func (a *app) load(ctx context.Context, query string) ([]noteView, error) {
	items, err := a.store.List(ctx, query)
	if err != nil {
		return nil, err
	}
	wib := time.FixedZone("WIB", 7*60*60)
	result := make([]noteView, 0, len(items))
	for _, n := range items {
		initial := "?"
		if n.Author != "" {
			initial = strings.ToUpper(string([]rune(n.Author)[0]))
		}
		result = append(result, noteView{n.ID, n.Author, initial, n.Content, n.CreatedAt.Format(time.RFC3339Nano), n.CreatedAt.In(wib).Format("02 Jan · 15:04") + " WIB"})
	}
	return result, nil
}

func (a *app) render(w http.ResponseWriter, status int, p page) {
	var buf bytes.Buffer
	if err := a.tmpl.Execute(&buf, p); err != nil {
		log.Printf("render template: %v", err)
		http.Error(w, "Halaman belum dapat ditampilkan.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(buf.Bytes())
}

func (a *app) home(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q != "" && !validText(q, 100) {
		a.render(w, http.StatusBadRequest, page{Error: "Pencarian maksimal 100 karakter dan harus berupa teks valid."})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	items, err := a.load(ctx, q)
	if err != nil {
		log.Printf("list notes: %v", err)
		http.Error(w, "Catatan belum dapat dimuat.", 500)
		return
	}
	p := page{Notes: items, Query: q}
	if r.URL.Query().Get("posted") == "1" {
		p.Message = "Catatanmu berhasil diposting."
	}
	a.render(w, http.StatusOK, p)
}

func (a *app) create(w http.ResponseWriter, r *http.Request) {
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/x-www-form-urlencoded" {
		http.Error(w, "Gunakan form application/x-www-form-urlencoded.", http.StatusUnsupportedMediaType)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8*1024)
	if err := r.ParseForm(); err != nil {
		status := http.StatusBadRequest
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			status = http.StatusRequestEntityTooLarge
		}
		http.Error(w, "Form tidak valid atau terlalu besar.", status)
		return
	}
	author := strings.TrimSpace(r.PostForm.Get("author"))
	content := strings.TrimSpace(r.PostForm.Get("content"))
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	if !validText(author, 40) || !validText(content, 280) {
		items, err := a.load(ctx, "")
		if err != nil {
			log.Printf("load validation page: %v", err)
			http.Error(w, "Catatan belum dapat dimuat.", 500)
			return
		}
		a.render(w, http.StatusUnprocessableEntity, page{Notes: items, Author: author, Content: content, Error: "Isi nama 1–40 karakter dan catatan 1–280 karakter."})
		return
	}
	if err := a.store.Create(ctx, author, content); err != nil {
		log.Printf("create note: %v", err)
		a.render(w, http.StatusInternalServerError, page{Author: author, Content: content, Error: "Catatan belum tersimpan. Silakan coba lagi."})
		return
	}
	http.Redirect(w, r, "/?posted=1", http.StatusSeeOther)
}
