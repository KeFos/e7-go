package handler

import "database/sql"

type Handler struct {
	Db *sql.DB
}
