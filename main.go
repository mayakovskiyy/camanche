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

	r.HandleFunc("/api", server.ServerHandler).Methods("GET")
	r.HandleFunc("/api/tracks", server.TrackList).Methods("GET")
	r.HandleFunc("/api/tracks", server.TrackPost).Methods("POST")
	r.HandleFunc("/api/tracks/{id}", server.TrackGet).Methods("GET")
	r.HandleFunc("/api/tracks/{id}", server.TrackPut).Methods("PUT")
	r.HandleFunc("/api/tracks/{id}", server.TrackDelete).Methods("DELETE")

	r.HandleFunc("/api/links", server.LinkList).Methods("GET")
	r.HandleFunc("/api/links", server.LinkPost).Methods("POST")
	r.HandleFunc("/api/links/{id}", server.LinkGet).Methods("GET")
	r.HandleFunc("/api/links/{id}", server.LinkPut).Methods("PUT")
	r.HandleFunc("/api/links/{id}", server.LinkDelete).Methods("DELETE")

	fmt.Println("Camanche Server is ready...")
	http.ListenAndServe(":8008", r)
}
