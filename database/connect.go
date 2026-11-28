package database

import (
	"database/sql"
	"log"
	// "os"

	_ "github.com/lib/pq"
)

var Db *sql.DB

func ConnectDB() {
	var err error

	connectSTR := "user=e7admin password=e7admin dbname=epic7db sslmode=disable"
	// connectSTR := os.Getenv("DATABASE_URL")
	Db, err = sql.Open("postgres", connectSTR)

	if err != nil {
		log.Fatal(err)
	}

	if err = Db.Ping(); err != nil {
		log.Fatal("Failed to ping database: ", err)
	}
}
