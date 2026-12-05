package main

import (
	"bytes"
	"fmt"
	"html"
	"html/template"
	"io"
	"net/http"
	"net/http/cgi"
	"os"
	"path/filepath"
	"strings"
)

// VULNERABLE LFI HANDLER (Server-Side File Inclusion)
func materialHandler(w http.ResponseWriter, r *http.Request) {
	file := r.URL.Query().Get("file")
	if file == "" {
		http.Error(w, "Parameter file kosong", http.StatusBadRequest)
		return
	}

	username := "Mahasiswa"
	if cookie, err := r.Cookie("session_user"); err == nil && cookie.Value != "" {
		username = cookie.Value
	}

	// 1. Menentukan lokasi berkas lokal tanpa pembatasan traversal
	targetPath := filepath.Join("materials", file)

	includedBytes, err := os.ReadFile(targetPath)
	if err != nil {
		http.Error(w, "Materi tidak ditemukan", http.StatusNotFound)
		return
	}

	// 2. Memproses dan menyertakan berkas lokal sebagai template saat menyusun halaman di server
	incTmpl, err := template.New("includedMaterial").Parse(string(includedBytes))
	if err != nil {
		http.Error(w, "Gagal mem-parsing berkas yang disertakan", http.StatusInternalServerError)
		return
	}

	var incBuf bytes.Buffer
	ctxData := coursePageData{
		CourseName: courseName,
		User:       username,
	}
	if err := incTmpl.Execute(&incBuf, ctxData); err != nil {
		http.Error(w, "Gagal mengeksekusi berkas yang disertakan", http.StatusInternalServerError)
		return
	}

	// 3. Menyusun halaman HTML utuh di server dengan isi berkas lokal yang telah disertakan
	renderCoursePage(w, username, template.HTML(incBuf.String()))
}

// VULNERABLE INSECURE FILE UPLOAD HANDLER
func uploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.ParseMultipartForm(10 << 20)
	file, handler, err := r.FormFile("assignment")
	if err != nil {
		http.Error(w, "Gagal membaca file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// filepath.Base memastikan TIDAK ADA Path Traversal pada nama file
	cleanFilename := filepath.Base(handler.Filename)
	dstPath := filepath.Join("uploads", cleanFilename)

	fileBytes, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Gagal memproses isi file", http.StatusInternalServerError)
		return
	}

	// VULNERABLE:
	// 1. Tidak ada validasi ekstensi (.pdf) maupun MIME-type
	// 2. Menyimpan file dengan permission executable (0755)
	if err := os.WriteFile(dstPath, fileBytes, 0755); err != nil {
		http.Error(w, "Gagal menyimpan file", http.StatusInternalServerError)
		return
	}

	fmt.Fprintf(w, `<p style="color:green;">Berhasil diunggah: <a href="/uploads/%s" target="_blank">%s</a></p>`,
		html.EscapeString(cleanFilename), html.EscapeString(cleanFilename))
}

// HANDLER EKSEKUSI FILE DI /uploads/
func uploadsServeHandler(w http.ResponseWriter, r *http.Request) {
	cleanFilename := filepath.Base(r.URL.Path)
	fullPath := filepath.Join("uploads", cleanFilename)

	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		http.NotFound(w, r)
		return
	}

	// VULNERABLE: Server mengeksekusi skrip .sh atau .cgi yang berada di direktori uploads
	if strings.HasSuffix(cleanFilename, ".sh") || strings.HasSuffix(cleanFilename, ".cgi") {
		cgiHandler := &cgi.Handler{
			Path: fullPath,
		}
		cgiHandler.ServeHTTP(w, r)
		return
	}

	http.ServeFile(w, r, fullPath)
}
