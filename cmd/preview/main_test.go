package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestPreviewForms(t *testing.T) {
	t.Chdir("../..")
	handler := newHandler()
	request := func(method, path, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		if method == "POST" {
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	if w := request("GET", "/", ""); w.Code != 200 || !strings.Contains(w.Body.String(), "Catatan terbaru") {
		t.Fatalf("home: %d %s", w.Code, w.Body.String())
	}
	// Form tersimpan sementara dan ditampilkan dengan escaping HTML aktif.
	input := url.Values{"author": {"Penguji"}, "content": {"<b>Catatan uji</b>"}}
	if w := request("POST", "/notes", input.Encode()); w.Code != http.StatusSeeOther {
		t.Fatalf("post: %d", w.Code)
	}
	w := request("GET", "/?q=Catatan+uji", "")
	if !strings.Contains(w.Body.String(), "&lt;b&gt;Catatan uji&lt;/b&gt;") || !strings.Contains(w.Body.String(), "1 catatan") {
		t.Fatal("hasil pencarian/escaping salah")
	}
	if w := request("GET", "/?q=tidak-ada-hasil-xyz", ""); !strings.Contains(w.Body.String(), "Belum ada yang cocok.") {
		t.Fatal("empty state tidak muncul")
	}
	input.Set("content", strings.Repeat("a", 281))
	if w := request("POST", "/notes", input.Encode()); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("batas karakter: %d", w.Code)
	}
	for _, path := range []string{"/static/css/style.css", "/static/js/app.js"} {
		if w := request("GET", path, ""); w.Code != 200 {
			t.Fatalf("asset %s: %d", path, w.Code)
		}
	}
}
