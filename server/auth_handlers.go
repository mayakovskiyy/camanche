package server

import "net/http"

func AuthGet(w http.ResponseWriter, r *http.Request) {
	// SELECT id, uid, username FROM users WHERE id = ?
	http.Error(w, "not implemented", http.StatusNotImplemented)
}

func AuthPost(w http.ResponseWriter, r *http.Request) {
	// INSERT INTO users (uid, username, pwd_hash) VALUES (?, ?, ?)
	http.Error(w, "not implemented", http.StatusNotImplemented)
}

func AuthPut(w http.ResponseWriter, r *http.Request) {
	// UPDATE users SET username = ? WHERE id = ?
	http.Error(w, "not implemented", http.StatusNotImplemented)
}

func AuthDelete(w http.ResponseWriter, r *http.Request) {
	// DELETE FROM users WHERE id = ?
	http.Error(w, "not implemented", http.StatusNotImplemented)
}
