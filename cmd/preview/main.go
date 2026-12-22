// preview menjalankan desain dengan data sementara di memori, tanpa SQLite.
// Jalankan dari root proyek. Gunakan hanya untuk preview lokal.
package main

import (
	"html/template"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

type note struct {
	ID                                              int
	Author, Initial, Content, DateTime, DisplayTime string
}

type page struct {
	Notes                                  []note
	Query, Author, Content, Message, Error string
}

func makeNote(id int, author, content string, created time.Time) note {
	initial := strings.ToUpper(string([]rune(author)[0]))
	return note{id, author, initial, content, created.Format(time.RFC3339), created.Format("02 Jan · 15:04")}
}

func newHandler() http.Handler {
	tmpl := template.Must(template.ParseFiles("web/templates/index.html"))
	var mu sync.Mutex
	now := time.Now()
	notes := []note{
		makeNote(3, "Nara", "Ternyata istirahat juga bagian dari proses. Tidak harus selalu berlari untuk sampai.", now.Add(-12*time.Minute)),
		makeNote(2, "Jova", "Ide hari ini: bikin ruang kecil untuk menyimpan pikiran. Sederhana, tapi bisa jadi awal sesuatu yang berarti.", now.Add(-45*time.Minute)),
		makeNote(1, "Dira", "Hujan sore, playlist lama, dan satu halaman yang akhirnya selesai. Hal kecil yang cukup untuk hari ini.", now.Add(-2*time.Hour)),
	}
	nextID := 4
	render := func(w http.ResponseWriter, status int, p page) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self'; script-src 'self'; img-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
		w.WriteHeader(status)
		if err := tmpl.Execute(w, p); err != nil {
			log.Printf("render: %v", err)
		}
	}
	snapshot := func(q string) []note {
		mu.Lock()
		defer mu.Unlock()
		out := []note{}
		for _, n := range notes {
			if q == "" || strings.Contains(strings.ToLower(n.Content), strings.ToLower(q)) {
				out = append(out, n)
				if len(out) == 20 {
					break
				}
			}
		}
		return out
	}
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		q := strings.TrimSpace(r.URL.Query().Get("q"))
		p := page{Query: q}
		if utf8.RuneCountInString(q) > 100 {
			p.Query = ""
			p.Error = "Pencarian maksimal 100 karakter."
			p.Notes = snapshot("")
			render(w, http.StatusBadRequest, p)
			return
		}
		p.Notes = snapshot(q)
		if r.URL.Query().Get("posted") == "1" {
			p.Message = "Catatanmu berhasil diposting."
		}
		render(w, http.StatusOK, p)
	})
	mux.HandleFunc("POST /notes", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 8*1024)
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Form tidak valid atau terlalu besar.", http.StatusBadRequest)
			return
		}
		author := strings.TrimSpace(r.PostForm.Get("author"))
		content := strings.TrimSpace(r.PostForm.Get("content"))
		valid := utf8.ValidString(author) && utf8.ValidString(content) && author != "" && content != "" && utf8.RuneCountInString(author) <= 40 && utf8.RuneCountInString(content) <= 280 && !strings.ContainsRune(author+content, 0)
		if !valid {
			render(w, http.StatusUnprocessableEntity, page{Notes: snapshot(""), Author: author, Content: content, Error: "Isi nama 1–40 karakter dan catatan 1–280 karakter."})
			return
		}
		mu.Lock()
		notes = append([]note{makeNote(nextID, author, content, time.Now())}, notes...)
		nextID++
		if len(notes) > 100 {
			notes = notes[:100]
		}
		mu.Unlock()
		http.Redirect(w, r, "/?posted=1", http.StatusSeeOther)
	})
	return http.NewCrossOriginProtection().Handler(mux)
}

func main() {
	server := &http.Server{Addr: "127.0.0.1:8080", Handler: newHandler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16 * 1024}
	log.Print("Preview: http://127.0.0.1:8080 — data sementara; hilang saat server berhenti")
	log.Fatal(server.ListenAndServe())
}
