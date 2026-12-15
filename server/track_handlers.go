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

const trackColumns = "id, uid, title, artist, album, duration, cover, link, path"

type trackResponse struct {
	ID int64 `json:"id"`
	models.Track
}

func (t *trackResponse) scan(row interface{ Scan(...any) error }) error {
	return row.Scan(&t.ID, &t.UID, &t.Title, &t.Artist, &t.Album, &t.Duration, &t.Cover, &t.Link, &t.Path)
}

func TrackList(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Conn().QueryContext(r.Context(), "SELECT "+trackColumns+" FROM tracks ORDER BY id")
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	tracks := []trackResponse{}
	for rows.Next() {
		var track trackResponse
		if err := track.scan(rows); err != nil {
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		tracks = append(tracks, track)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	writeTrackJSON(w, http.StatusOK, tracks)
}

func TrackGet(w http.ResponseWriter, r *http.Request) {
	id, ok := trackID(w, r)
	if !ok {
		return
	}
	writeTrack(w, db.Conn().QueryRowContext(r.Context(), "SELECT "+trackColumns+" FROM tracks WHERE id = ?", id))
}

func TrackPage(w http.ResponseWriter, r *http.Request) {
	var exists bool
	err := db.Conn().QueryRowContext(r.Context(), "SELECT EXISTS(SELECT 1 FROM tracks WHERE uid = ?)", mux.Vars(r)["uid"]).Scan(&exists)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	if !exists {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, "site/track.html")
}

func TrackGetByUID(w http.ResponseWriter, r *http.Request) {
	writeTrack(w, db.Conn().QueryRowContext(r.Context(), "SELECT "+trackColumns+" FROM tracks WHERE uid = ? ORDER BY id LIMIT 1", mux.Vars(r)["uid"]))
}

func writeTrack(w http.ResponseWriter, row *sql.Row) {
	var track trackResponse
	err := track.scan(row)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "track not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	writeTrackJSON(w, http.StatusOK, track)
}

func TrackPost(w http.ResponseWriter, r *http.Request) {
	var track models.Track
	if err := json.NewDecoder(r.Body).Decode(&track); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	result, err := db.Conn().ExecContext(r.Context(),
		"INSERT INTO tracks (uid, title, artist, album, duration, cover, link, path) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		track.UID, track.Title, track.Artist, track.Album, track.Duration, track.Cover, track.Link, track.Path)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	id, err := result.LastInsertId()
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Location", "/api/tracks/"+strconv.FormatInt(id, 10))
	writeTrackJSON(w, http.StatusCreated, trackResponse{ID: id, Track: track})

}

func TrackPut(w http.ResponseWriter, r *http.Request) {
	id, ok := trackID(w, r)
	if !ok {
		return
	}
	var track models.Track
	if err := json.NewDecoder(r.Body).Decode(&track); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	result, err := db.Conn().ExecContext(r.Context(),
		"UPDATE tracks SET uid = ?, title = ?, artist = ?, album = ?, duration = ?, cover = ?, link = ?, path = ? WHERE id = ?",
		track.UID, track.Title, track.Artist, track.Album, track.Duration, track.Cover, id)
	if trackChanged(w, result, err) {
		writeTrackJSON(w, http.StatusOK, trackResponse{ID: id, Track: track})
	}
}

func TrackDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := trackID(w, r)
	if !ok {
		return
	}
	result, err := db.Conn().ExecContext(r.Context(), "DELETE FROM tracks WHERE id = ?", id)
	if trackChanged(w, result, err) {
		w.WriteHeader(http.StatusNoContent)
	}
}

func trackID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "invalid track ID", http.StatusBadRequest)
		return 0, false
	}
	return id, true
}

func trackChanged(w http.ResponseWriter, result sql.Result, err error) bool {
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
		http.Error(w, "track not found", http.StatusNotFound)
		return false
	}
	return true
}

func writeTrackJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}
