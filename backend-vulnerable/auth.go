package main

import (
	"net/http"
	"sync"
)

var (
	users = map[string]string{
		"admin": "admingantengbanget",
	}
	mu sync.RWMutex
)

func registerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	user := r.FormValue("username")
	pass := r.FormValue("password")

	mu.Lock()
	users[user] = pass
	mu.Unlock()

	http.SetCookie(w, &http.Cookie{Name: "session_user", Value: user, Path: "/"})
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	user := r.FormValue("username")
	pass := r.FormValue("password")

	mu.RLock()
	savedPass, exists := users[user]
	mu.RUnlock()

	if !exists || savedPass != pass {
		http.Error(w, "Nama pengguna atau kata sandi salah", http.StatusUnauthorized)
		return
	}

	http.SetCookie(w, &http.Cookie{Name: "session_user", Value: user, Path: "/"})
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func logoutHandler(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{Name: "session_user", Value: "", MaxAge: -1, Path: "/"})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
