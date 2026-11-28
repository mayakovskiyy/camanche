package main

import (
	server "camanche/server"
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	fmt.Println("Camanche has started...")

	r := mux.NewRouter()

	r.HandleFunc("/api", server.ServerHandler).Methods("GET")

	fmt.Println("Camanche Server is ready...")
	http.ListenAndServe(":8008", r)
}
