package handler

import (
	"database/sql"
	"fmt"
	// "os"

	_ "github.com/lib/pq"
)

func ConnectDB() (*sql.DB, error) {
	var err error

  connectSTR := "host=localhost port=5432 user=e7admin password=e7admin dbname=epic7db sslmode=disable"
	// connectSTR := os.Getenv("DATABASE_URL")
	db, err := sql.Open("postgres", connectSTR)

	if err != nil {
		return nil, fmt.Errorf("Failed to connect database: %w", err)
	}

	if err = db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("Failed to ping database: %w", err)
	}

	return db, nil
}
