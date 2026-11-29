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

const linkColumns = "id, uid, path, link"

type linkResponse struct {
	ID int64 `json:"id"`
	models.Link
}

func (t *linkResponse) scan(row interface{ Scan(...any) error }) error {
	return row.Scan(&t.ID, &t.UID, &t.Path, &t.Link.Link)
}

func LinkList(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Conn().QueryContext(r.Context(), "SELECT "+linkColumns+" FROM links ORDER BY id")
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	links := []linkResponse{}
	for rows.Next() {
		var link linkResponse
		if err := link.scan(rows); err != nil {
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		links = append(links, link)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	writeLinkJSON(w, http.StatusOK, links)
}

func LinkGet(w http.ResponseWriter, r *http.Request) {
	id, ok := linkID(w, r)
	if !ok {
		return
	}
	var link linkResponse
	err := link.scan(db.Conn().QueryRowContext(r.Context(), "SELECT "+linkColumns+" FROM links WHERE id = ?", id))
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "link not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	writeLinkJSON(w, http.StatusOK, link)
}

func LinkPost(w http.ResponseWriter, r *http.Request) {
	var link models.Link
	if err := json.NewDecoder(r.Body).Decode(&link); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	result, err := db.Conn().ExecContext(r.Context(),
		"INSERT INTO links (uid, path, link) VALUES (?, ?, ?)",
		link.UID, link.Path, link.Link)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	id, err := result.LastInsertId()
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Location", "/api/links/"+strconv.FormatInt(id, 10))
	writeLinkJSON(w, http.StatusCreated, linkResponse{ID: id, Link: link})
}

func LinkPut(w http.ResponseWriter, r *http.Request) {
	id, ok := linkID(w, r)
	if !ok {
		return
	}
	var link models.Link
	if err := json.NewDecoder(r.Body).Decode(&link); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	result, err := db.Conn().ExecContext(r.Context(),
		"UPDATE links SET uid = ?, path = ?, link = ? WHERE id = ?",
		link.UID, link.Path, link.Link, id)
	if linkChanged(w, result, err) {
		writeLinkJSON(w, http.StatusOK, linkResponse{ID: id, Link: link})
	}
}

func LinkDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := linkID(w, r)
	if !ok {
		return
	}
	result, err := db.Conn().ExecContext(r.Context(), "DELETE FROM links WHERE id = ?", id)
	if linkChanged(w, result, err) {
		w.WriteHeader(http.StatusNoContent)
	}
}

func linkID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "invalid link ID", http.StatusBadRequest)
		return 0, false
	}
	return id, true
}

func linkChanged(w http.ResponseWriter, result sql.Result, err error) bool {
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return false
	}
	count, err := result.RowsAffected()
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return false
	}
	if count == 0 {
		http.Error(w, "link not found", http.StatusNotFound)
		return false
	}
	return true
}

func writeLinkJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}
