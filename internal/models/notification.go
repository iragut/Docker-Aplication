package models

import "time"

type Notification struct {
	Id         int       `json:"id"`
	User_id    string    `json:"user_id"`
	Curator_id string    `json:"curator_id"`
	Review_id  int       `json:"review_id"`
	Message    string    `json:"message"`
	Is_read    bool      `json:"is_read"`
	Created_at time.Time `json:"created_at"`
}

type Follower struct {
	Id         int       `json:"id"`
	User_id    string    `json:"user_id"`
	Curator_id string    `json:"curator_id"`
	Created_at time.Time `json:"created_at"`
}
