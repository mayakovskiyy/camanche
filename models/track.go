package models

type Track struct {
	UID      string  `json:"uid"`
	Title    string  `json:"title"`
	Artist   string  `json:"artist"`
	Album    *string `json:"album"`
	Duration int     `json:"duration"`
	Cover    *string `json:"cover"`
	Link     string  `json:"link"`
	Path     string  `json:"path"`
}
