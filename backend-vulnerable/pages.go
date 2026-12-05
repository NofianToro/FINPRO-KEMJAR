package main

import (
	"fmt"
	"html/template"
	"net/http"
)

type coursePageData struct {
	PageHead        template.HTML
	CourseName      string
	User            string
	MaterialContent template.HTML
}

const courseName = "Aljut Lanjut"
const pageHead = `<meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<style>
* { box-sizing: border-box; }
body { margin: 0; background: #f6f5ef; color: #193e37; font: 1rem/1.55 system-ui, sans-serif; }
header, main { max-width: 54rem; margin: auto; padding: 1.25rem; }
header { display: flex; justify-content: space-between; align-items: center; border-bottom: 1px solid #bccbc3; }
header strong { letter-spacing: .08em; }
h1, h2, h3 { line-height: 1.2; }
h1 { font-family: Georgia, serif; font-size: clamp(2rem, 6vw, 3.5rem); margin: .5em 0; }
section { padding: 1.25rem; background: white; border: 1px solid #ccd5ce; border-radius: .6rem; margin: 1rem 0; }
section > :first-child { margin-top: 0; }
.grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 18rem), 1fr)); gap: 1rem; }
label { display: block; margin-bottom: .8rem; }
input { display: block; width: 100%; padding: .5rem; font: inherit; }
button { font: inherit; background: #21594d; color: white; padding: .5rem .9rem; border: 0; border-radius: .35rem; cursor: pointer; margin: .2rem 0; }
a { color: #21594d; }
#material-box { margin-top: 1rem; padding: 1rem; border-left: .25rem solid #b38b42; background: #faf8f1; }
</style>`

const coursePageTemplate = `<!DOCTYPE html>
<html lang="id">
<head>{{.PageHead}}<title>{{.CourseName}} · EMBAK3</title>
	<script src="https://unpkg.com/htmx.org@2.0.4"></script>
</head>
<body><header><strong>EMBAK3</strong><a href="/logout">Keluar</a></header><main>
	<h1>{{.CourseName}}</h1>
	<p>Selamat datang, {{.User}}. Anda terdaftar di kelas ini.</p>
	<section><h2>Materi kuliah</h2>
	<button hx-get="/material?file=chap1.html" hx-select="#material-box" hx-target="#material-box" hx-swap="outerHTML">Bab 1 · Kuadrat terkecil nonlinear</button>
	<button hx-get="/material?file=chap2.html" hx-select="#material-box" hx-target="#material-box" hx-swap="outerHTML">Bab 2 · Pencocokan kurva</button>
	<div id="material-box" aria-live="polite">{{.MaterialContent}}</div></section>
	<section><h2>Pengumpulan tugas</h2>
	<p>Pilih berkas laporan, lalu tekan Kumpulkan tugas.</p>
	<form hx-post="/assignment/upload" hx-encoding="multipart/form-data" hx-target="#upload-status">
		<label>Berkas laporan<input type="file" name="assignment" required></label>
		<button type="submit">Kumpulkan tugas</button>
	</form>
	<div id="upload-status" aria-live="polite"></div></section>
</main></body>
</html>`

func renderCoursePage(w http.ResponseWriter, user string, materialHTML template.HTML) {
	tmpl, err := template.New("coursePage").Parse(coursePageTemplate)
	if err != nil {
		http.Error(w, "Gagal memuat template halaman", http.StatusInternalServerError)
		return
	}

	data := coursePageData{
		PageHead:        template.HTML(pageHead),
		CourseName:      courseName,
		User:            user,
		MaterialContent: materialHTML,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, "Gagal merender halaman", http.StatusInternalServerError)
	}
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	if _, err := r.Cookie("session_user"); err == nil {
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	fmt.Fprint(w, `<!DOCTYPE html>
<html lang="id">
<head>`+pageHead+`<title>Masuk · EMBAK3</title></head>
<body><header><strong>EMBAK3</strong></header><main>
	<h1>`+courseName+`</h1>
	<p>Masuk untuk membaca materi dan mengumpulkan tugas. Akun baru langsung terdaftar di kelas ini.</p>
	<div class="grid">
	<section><h2>Masuk</h2><form method="POST" action="/login">
		<label>Nama pengguna<input name="username" autocomplete="username" required></label>
		<label>Kata sandi<input type="password" name="password" autocomplete="current-password" required></label>
		<button type="submit">Masuk</button>
	</form></section>
	<section><h2>Daftar akun mahasiswa</h2><form method="POST" action="/register">
		<label>Nama pengguna baru<input name="username" autocomplete="username" required></label>
		<label>Kata sandi baru<input type="password" name="password" autocomplete="new-password" required></label>
		<button type="submit">Daftar</button>
	</form></section></div>
</main></body>
</html>`)
}

func dashboardHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_user")
	if err != nil || cookie.Value == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	renderCoursePage(w, cookie.Value, template.HTML("Pilih bab untuk membaca materinya."))
}
