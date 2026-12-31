package main

import (
	"camanche/db"
	server "camanche/server"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	fmt.Println("Camanche has started...")

	if err := db.InitDB("camanche.db"); err != nil {
		log.Fatal(err)
	}
	defer db.Conn().Close()

	r := mux.NewRouter()

	r.Handle("/", http.RedirectHandler("/list", http.StatusFound)).Methods(http.MethodGet, http.MethodHead)

	r.HandleFunc("/auth", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "site/auth.html")
	}).Methods(http.MethodGet)
	r.HandleFunc("/post", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "site/post.html")
	}).Methods(http.MethodGet)
	r.HandleFunc("/list", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "site/tracks.html")
	}).Methods(http.MethodGet)

	r.HandleFunc("/track/{uid}", server.TrackPage).Methods(http.MethodGet)
	r.HandleFunc("/api/tracks/uid/{uid}", server.TrackGetByUID).Methods(http.MethodGet)
	r.HandleFunc("/api", server.ServerHandler).Methods("GET")
	r.HandleFunc("/api/tracks", server.TrackList).Methods("GET")
	r.HandleFunc("/api/tracks", server.TrackPost).Methods("POST")
	r.HandleFunc("/api/tracks/{id}", server.TrackGet).Methods("GET")
	r.HandleFunc("/api/tracks/{id}", server.TrackPut).Methods("PUT")
	r.HandleFunc("/api/tracks/{id}", server.TrackDelete).Methods("DELETE")
	r.HandleFunc("/api/upload", server.UploadFile)
	r.PathPrefix("/media/").Handler(http.StripPrefix("/media/", http.FileServer(http.Dir("./media")))).Methods(http.MethodGet, http.MethodHead)

	if err := http.ListenAndServe(":8008", r); err != nil {
		log.Fatalf("Camanche: HTTP server: %v", err)
	}

}
