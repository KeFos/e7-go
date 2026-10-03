package database

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

var Db *sql.DB

func ConnectDB() {
	var err error

	connectSTR := "user=postgres password=postgres dbname=epic7db sslmode=disable"
	Db, err = sql.Open("postgres", connectSTR)

	if err != nil {
		log.Fatal(err)
	}

	if err = Db.Ping(); err != nil {
		log.Fatal("Failed to ping database: ", err)
	}
}
