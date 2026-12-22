// Package db implements a sqlite database for local storage
package db

import (
	"database/sql"

	_ "modernc.org/sqlite" // registers the "sqlite" driver
)

func ConnectSqlite() (*sql.DB, error) {
	db, err := sql.Open("sqlite", "auth.db")
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT UNIQUE NOT NULL,
    password_hash TEXT NOT NULL
)`)
	if err != nil {
		return nil, err
	}
	return db, nil
}
