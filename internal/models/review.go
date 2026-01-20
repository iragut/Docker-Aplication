package models

import "time"

type Review struct {
	Id          int       `json:"id"`
	Curator_id  string    `json:"curator_id"`
	Location_id string    `json:"location_id"`
	Content     string    `json:"content"`
	Rating      int       `json:"rating"`
	Images      string    `json:"images"`
	Created_at  time.Time `json:"created_at"`
}
