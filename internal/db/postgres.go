package db

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

func Connect(dbURL string) *sql.DB {
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("failed to open database connection string: %v", err)
	}

	if err := db.Ping(); err != nil {
		log.Printf("warning: unable to ping database on startup: %v", err)
	}

	return db
}