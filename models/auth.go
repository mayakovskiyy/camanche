package models

type AuthPost struct {
	ID string `json:"id"`
	UID string `json:"uid"`
	Username string `json:"username"`
	PwdHash string `json:"pwdhash"`
}

type AuthGet struct {
	ID string `json:"id"`
	UID string `json:"uid"`
	Username string `json:"username"`
}
