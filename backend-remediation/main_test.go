package main

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestRemediation(t *testing.T) {
	dir := t.TempDir()
	a := &app{dir: dir, users: map[string]account{}, sessions: map[string]string{}, reports: map[string]string{}}
	router := a.routes()
	send := func(r *http.Request, cookie *http.Cookie, want int) *httptest.ResponseRecorder {
		t.Helper()
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s: status %d, want %d", r.Method, r.URL.Path, w.Code, want)
		}
		return w
	}
	form := func(path, user, pass string, want int) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", path, strings.NewReader(url.Values{"username": {user}, "password": {pass}}.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		return send(r, nil, want)
	}
	student := form("/register", "satu", "contoh", 303).Result().Cookies()[0]
	other := form("/register", "dua", "contoh", 303).Result().Cookies()[0]
	form("/login", "satu", "keliru", 401)
	form("/login", "satu", "contoh", 303)
	get := func(path string, c *http.Cookie, status int) *httptest.ResponseRecorder {
		return send(httptest.NewRequest("GET", path, nil), c, status)
	}
	get("/dashboard", student, 200)
	get("/material?file=chap1.html", nil, 303)
	for file, ch := range chapters {
		w := get("/material?file="+file, student, 200)
		if !strings.Contains(w.Body.String(), "<h3>"+ch.Title+"</h3>") {
			t.Fatal("Bab gagal dirender")
		}
	}
	if len(chapters) != 2 {
		t.Fatal("Kedua bab harus tersedia")
	}
	get("/material?file=catatan-lain.html", student, 404)
	get("/material", student, 404)
	get("/assignment/upload", student, 405)
	get("/route-lain", student, 404)
	upload := func(name string, data []byte, c *http.Cookie, status int) *httptest.ResponseRecorder {
		var body bytes.Buffer
		m := multipart.NewWriter(&body)
		p, err := m.CreateFormFile("assignment", name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = p.Write(data); err != nil {
			t.Fatal(err)
		}
		if err = m.Close(); err != nil {
			t.Fatal(err)
		}
		r := httptest.NewRequest("POST", "/assignment/upload", &body)
		r.Header.Set("Content-Type", m.FormDataContentType())
		return send(r, c, status)
	}
	sample := []byte("%PDF-1.4\n% fixture untuk uji penanda format\n%%EOF\n")
	upload("laporan.pdf", sample, nil, 303)
	upload("laporan.txt", sample, student, 415)
	upload("laporan.pdf", []byte("catatan biasa"), student, 415)
	upload("laporan.pdf", []byte("%PDF-1.4\n"), student, 415)
	upload("laporan.pdf", make([]byte, maxReport+1), student, 413)
	upload("laporan.pdf", make([]byte, maxReport+(128<<10)), student, 413)
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 0 {
		t.Fatal("Berkas yang ditolak tersimpan")
	}
	link := regexp.MustCompile(`href="(/uploads/[A-Za-z0-9]+)"`)
	for i := 0; i < 2; i++ {
		w := upload("laporan.PDF", sample, student, 200)
		match := link.FindStringSubmatch(w.Body.String())
		if match == nil {
			t.Fatal("Tautan unduh hilang")
		}
		path := match[1]
		result := get(path, student, 200)
		body, err := io.ReadAll(result.Result().Body)
		if err != nil || !bytes.Equal(body, sample) || !strings.HasPrefix(result.Header().Get("Content-Disposition"), "attachment") || result.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Fatal("Unduhan salah")
		}
		stat, err := os.Stat(filepath.Join(dir, filepath.Base(path)))
		if err != nil || stat.Mode().Perm() != 0600 {
			t.Fatal("Izin penyimpanan salah")
		}
		get(path, other, 404)
		get(path, nil, 303)
	}
	entries, err = os.ReadDir(dir)
	if err != nil || len(entries) != 2 {
		t.Fatal("Unggahan dengan nama sama harus terpisah")
	}
	get("/logout", student, 303)
	get("/dashboard", student, 303)
}
