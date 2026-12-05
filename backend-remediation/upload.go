package main

import (
	"bytes"
	"crypto/rand"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const maxReport = 5 << 20

func (a *app) upload(w http.ResponseWriter, r *http.Request, user string) {
	r.Body = http.MaxBytesReader(w, r.Body, maxReport+(64<<10))
	if err := r.ParseMultipartForm(maxReport); err != nil {
		var limit *http.MaxBytesError
		if errors.As(err, &limit) {
			http.Error(w, "Permintaan terlalu besar", 413)
		} else {
			http.Error(w, "Formulir berkas tidak valid", 400)
		}
		return
	}
	defer r.MultipartForm.RemoveAll()
	files := r.MultipartForm.File["assignment"]
	if len(files) != 1 || len(r.MultipartForm.File) != 1 {
		http.Error(w, "Pilih satu laporan PDF", 400)
		return
	}
	f := files[0]
	if f.Size > maxReport {
		http.Error(w, "Ukuran maksimum 5 MiB", 413)
		return
	}
	if !strings.EqualFold(filepath.Ext(f.Filename), ".pdf") {
		http.Error(w, "Hanya PDF yang diterima", 415)
		return
	}
	src, err := f.Open()
	if err != nil {
		http.Error(w, "Gagal membaca laporan", 500)
		return
	}
	defer src.Close()
	data, err := io.ReadAll(src)
	if err != nil {
		http.Error(w, "Gagal membaca laporan", 500)
		return
	}
	if http.DetectContentType(data) != "application/pdf" || !bytes.HasSuffix(bytes.TrimSpace(data), []byte("%%EOF")) {
		http.Error(w, "Isi berkas tidak dikenali sebagai PDF", 415)
		return
	}
	id := rand.Text()
	path := filepath.Join(a.dir, id)
	dst, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		http.Error(w, "Gagal menyimpan laporan", 500)
		return
	}
	_, writeErr := dst.Write(data)
	closeErr := dst.Close()
	if writeErr != nil || closeErr != nil {
		os.Remove(path)
		http.Error(w, "Gagal menyimpan laporan", 500)
		return
	}
	a.mu.Lock()
	a.reports[id] = user
	a.mu.Unlock()
	render(w, user, nil, id)
}

func (a *app) download(w http.ResponseWriter, r *http.Request, user string) {
	id := r.PathValue("id")
	a.mu.RLock()
	owner, ok := a.reports[id]
	a.mu.RUnlock()
	if !ok || owner != user {
		http.NotFound(w, r)
		return
	}
	file, err := os.Open(filepath.Join(a.dir, id))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `attachment; filename="laporan.pdf"`)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, no-store")
	io.Copy(w, file)
}
