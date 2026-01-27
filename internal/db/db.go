// internal/db/db.go
package db

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

func Connect() *sql.DB {
	db, err := sql.Open("postgres", "host=db user=postgres password=root dbname=lab sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}

	return db
}
