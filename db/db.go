package db

import (
	"database/sql"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB
var createSQLTable string

func Conn() *sql.DB {
	return db
}

func InitDB(dbPath string) error {
	var err error

	db, err = sql.Open("sqlite3", dbPath)
	if err != nil {
		return err
	}

	db.SetMaxOpenConns(1)
	createSQLTable = `CREATE TABLE IF NOT EXISTS tracks (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    uid TEXT,
    title TEXT,
    artist TEXT,
    album TEXT NULL,
    duration INTEGER,
    cover TEXT NULL,
    link TEXT,
    path TEXT
	);`

	_, err = db.Exec(createSQLTable)
	if err != nil {
		db.Close()
	}

	createSQLTable = `CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    uid TEXT,
    username TEXT,
    pwd_hash TEXT
	);`

	_, err = db.Exec(createSQLTable)
	if err != nil {
		db.Close()
	}
	return err
}
