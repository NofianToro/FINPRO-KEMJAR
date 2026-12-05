package main

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

type account struct{ salt, hash []byte }
type app struct {
	mu       sync.RWMutex
	users    map[string]account
	sessions map[string]string
	reports  map[string]string // ID berkas ke nama pengguna pemilik.
	dir      string
}

func main() {
	const dir = "laporan-privat"
	if err := os.MkdirAll(dir, 0700); err != nil {
		log.Fatal(err)
	}
	a := &app{dir: dir, users: make(map[string]account), sessions: make(map[string]string), reports: make(map[string]string)}
	server := &http.Server{Addr: "127.0.0.1:8081", Handler: a.routes(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 30 * time.Second}
	log.Print("EMBAK3 remediasi berjalan di http://127.0.0.1:8081")
	log.Fatal(server.ListenAndServe())
}

type memberHandler func(http.ResponseWriter, *http.Request, string)

func (a *app) member(next memberHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := a.currentUser(r)
		if user == "" {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		next(w, r, user)
	}
}
func (a *app) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		if a.currentUser(r) != "" {
			http.Redirect(w, r, "/dashboard", 303)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, loginPage)
	})
	mux.HandleFunc("POST /register", a.authenticate)
	mux.HandleFunc("POST /login", a.authenticate)
	mux.HandleFunc("GET /logout", func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie("embak3_session"); err == nil {
			a.mu.Lock()
			delete(a.sessions, c.Value)
			a.mu.Unlock()
		}
		http.SetCookie(w, &http.Cookie{Name: "embak3_session", Path: "/", MaxAge: -1, HttpOnly: true})
		http.Redirect(w, r, "/", 303)
	})
	mux.HandleFunc("GET /dashboard", a.member(func(w http.ResponseWriter, r *http.Request, user string) { render(w, user, nil, "") }))
	mux.HandleFunc("GET /material", a.member(func(w http.ResponseWriter, r *http.Request, user string) {
		ch, ok := chapters[r.URL.Query().Get("file")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		render(w, user, &ch, "")
	}))
	mux.HandleFunc("POST /assignment/upload", a.member(a.upload))
	mux.HandleFunc("GET /uploads/{id}", a.member(a.download))
	return mux
}

func (a *app) currentUser(r *http.Request) string {
	c, err := r.Cookie("embak3_session")
	if err != nil {
		return ""
	}
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.sessions[c.Value]
}
func (a *app) authenticate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Formulir tidak valid", 400)
		return
	}
	user, pass := strings.TrimSpace(r.PostForm.Get("username")), r.PostForm.Get("password")
	if user == "" || len(user) > 128 || pass == "" || len(pass) > 1024 {
		http.Error(w, "Nama pengguna atau kata sandi tidak valid", 400)
		return
	}
	registering := r.URL.Path == "/register"
	a.mu.RLock()
	acc, exists := a.users[user]
	a.mu.RUnlock()
	if registering {
		acc.salt = []byte(rand.Text())
	} else if !exists {
		http.Error(w, "Login gagal", 401)
		return
	}
	hash, err := pbkdf2.Key(sha256.New, pass, acc.salt, 600000, 32)
	if err != nil {
		http.Error(w, "Gagal memproses akun", 500)
		return
	}
	if !registering && subtle.ConstantTimeCompare(hash, acc.hash) != 1 {
		http.Error(w, "Login gagal", 401)
		return
	}
	token := rand.Text()
	a.mu.Lock()
	if registering {
		if _, ok := a.users[user]; ok {
			a.mu.Unlock()
			http.Error(w, "Nama pengguna sudah terdaftar", 409)
			return
		}
		a.users[user] = account{acc.salt, hash}
	}
	a.sessions[token] = user
	a.mu.Unlock()
	http.SetCookie(w, &http.Cookie{Name: "embak3_session", Value: token, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: r.TLS != nil})
	http.Redirect(w, r, "/dashboard", 303)
}

func render(w http.ResponseWriter, user string, ch *chapter, id string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	data := struct {
		CourseName, User, Download string
		Chapter                    *chapter
	}{courseName, user, id, ch}
	if err := coursePage.Execute(w, data); err != nil {
		log.Print(err)
	}
}
