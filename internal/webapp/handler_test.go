package webapp

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"mini-notes/internal/notes"
)

type fakeStore struct {
	items []notes.Note
	fail  bool
}

func (s *fakeStore) Create(_ context.Context, author, content string) error {
	if s.fail {
		return errors.New("storage unavailable")
	}
	s.items = append([]notes.Note{{ID: int64(len(s.items) + 1), Author: author, Content: content, CreatedAt: time.Now().UTC()}}, s.items...)
	return nil
}
func (s *fakeStore) List(_ context.Context, q string) ([]notes.Note, error) {
	if s.fail {
		return nil, errors.New("storage unavailable")
	}
	result := []notes.Note{}
	for _, n := range s.items {
		if strings.Contains(strings.ToLower(n.Content), strings.ToLower(q)) {
			result = append(result, n)
		}
	}
	return result, nil
}
func request(h http.Handler, method, path, body, media string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if media != "" {
		r.Header.Set("Content-Type", media)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}
func TestCreateSearchAndValidation(t *testing.T) {
	t.Chdir("../..")
	s := &fakeStore{}
	h, err := New(s, "web/templates/index.html", "web/static")
	if err != nil {
		t.Fatal(err)
	}
	if w := request(h, "GET", "/", "", " "); w.Code != 200 || !strings.Contains(w.Body.String(), "Ruang ini menunggu ceritamu.") {
		t.Fatal("empty home failed")
	}
	form := url.Values{"author": {" Jova "}, "content": {" <b>Belajar Go</b> "}}
	w := request(h, "POST", "/notes", form.Encode(), "application/x-www-form-urlencoded")
	if w.Code != 303 || w.Header().Get("Location") != "/?posted=1" {
		t.Fatalf("post: %d", w.Code)
	}
	if len(s.items) != 1 || s.items[0].Author != "Jova" || s.items[0].Content != "<b>Belajar Go</b>" {
		t.Fatal("unexpected stored note")
	}
	w = request(h, "GET", "/?q=belajar", "", "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "&lt;b&gt;Belajar Go&lt;/b&gt;") {
		t.Fatal("search/escaping failed")
	}
	form.Set("content", strings.Repeat("界", 281))
	w = request(h, "POST", "/notes", form.Encode(), "application/x-www-form-urlencoded")
	if w.Code != 422 || len(s.items) != 1 {
		t.Fatal("invalid note was accepted")
	}
	form.Set("content", strings.Repeat("界", 280))
	if w := request(h, "POST", "/notes", form.Encode(), "application/x-www-form-urlencoded"); w.Code != 303 {
		t.Fatal("Unicode boundary rejected")
	}
	if w := request(h, "POST", "/notes", "{}", "application/json"); w.Code != 415 {
		t.Fatal("wrong media accepted")
	}
	if w := request(h, "POST", "/notes", strings.Repeat("x", 9000), "application/x-www-form-urlencoded"); w.Code != 413 {
		t.Fatalf("body size: %d", w.Code)
	}
	if w := request(h, "GET", "/?q="+strings.Repeat("a", 101), "", ""); w.Code != 400 {
		t.Fatal("long query accepted")
	}
	r := httptest.NewRequest("POST", "/notes", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal("cross-site write accepted")
	}
	for _, path := range []string{"/static/css/style.css", "/static/js/app.js"} {
		if w := request(h, "GET", path, "", ""); w.Code != 200 {
			t.Fatal(path)
		}
	}
}
func TestStorageErrorIsNotReportedAsSuccess(t *testing.T) {
	t.Chdir("../..")
	s := &fakeStore{fail: true}
	h, err := New(s, "web/templates/index.html", "web/static")
	if err != nil {
		t.Fatal(err)
	}
	form := url.Values{"author": {"Jova"}, "content": {"Halo"}}
	w := request(h, "POST", "/notes", form.Encode(), "application/x-www-form-urlencoded")
	if w.Code != 500 || w.Header().Get("Location") != "" || !strings.Contains(w.Body.String(), "Catatan belum tersimpan.") {
		t.Fatal("failed write reported incorrectly")
	}
}
