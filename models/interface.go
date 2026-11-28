package models

import "time"

type BaseData struct {
	Id int64 `json:"id"`
	Name string `json:"name"`
}

type Timestamp struct {
	CreatedAt time.Time `json:"created_at,omitempty"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}
