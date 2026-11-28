package server

import (
	"encoding/json"
	"net/http"
)

type FirstResp struct {
	Response string `json:"response"`
}

func ServerHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(FirstResp{Response: "Welcome to the Camanche API. Made by maya from Arken Project"})
}
