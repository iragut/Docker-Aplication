package models

import "time"

type Waypoint struct {
	Id         int       `json:"id"`
	User_id    string    `json:"user_id"`
	Location   string    `json:"location"`
	Notes      string    `json:"notes"`
	Images     string    `json:"images"`
	Created_at time.Time `json:"created_at"`
}
