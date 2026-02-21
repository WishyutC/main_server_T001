package database

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func Connect() {

	// db pql conf
	connStr := "host=127.0.0.1 user=postgres password=1234 dbname=main_server sslmode=disable"

	log.Println("🟡 Connecting to database...")

	db, err := sql.Open("postgres", connStr)

	if err != nil {

		log.Fatal(err)

	}

	DB = db

	log.Println("Database connected 🟢")
}
