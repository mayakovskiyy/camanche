package server

import (
	"camanche/db"
	"camanche/models"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

func AuthGet(w http.ResponseWriter, r *http.Request) {
	id, ok := userID(w, r)
	if !ok {
		return
	}
	row := db.Conn().QueryRowContext(r.Context(), "SELECT id, uid, username FROM users WHERE id = ?", id)
	writeUser(w, http.StatusOK, row)
}

func AuthPost(w http.ResponseWriter, r *http.Request) {
	var user models.AuthPost
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	if user.UID == "" || user.Username == "" || user.PwdHash == "" {
		http.Error(w, "uid, username and pwdhash are required", http.StatusBadRequest)
		return
	}

	row := db.Conn().QueryRowContext(r.Context(),
		"INSERT INTO users (uid, username, pwd_hash) VALUES (?, ?, ?) RETURNING id, uid, username",
		user.UID, user.Username, user.PwdHash)
	writeUser(w, http.StatusCreated, row)
}

func AuthPut(w http.ResponseWriter, r *http.Request) {
	id, ok := userID(w, r)
	if !ok {
		return
	}
	var user models.AuthGet
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	if user.Username == "" {
		http.Error(w, "username is required", http.StatusBadRequest)
		return
	}

	row := db.Conn().QueryRowContext(r.Context(),
		"UPDATE users SET username = ? WHERE id = ? RETURNING id, uid, username", user.Username, id)
	writeUser(w, http.StatusOK, row)
}

func AuthDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := userID(w, r)
	if !ok {
		return
	}
	result, err := db.Conn().ExecContext(r.Context(), "DELETE FROM users WHERE id = ?", id)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	count, err := result.RowsAffected()
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	if count == 0 {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func userID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "invalid user ID", http.StatusBadRequest)
		return 0, false
	}
	return id, true
}

func writeUser(w http.ResponseWriter, status int, row *sql.Row) {
	var user models.AuthGet
	err := row.Scan(&user.ID, &user.UID, &user.Username)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(user)
}
