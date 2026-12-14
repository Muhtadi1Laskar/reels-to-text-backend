package model

import "time"

type JobModel struct {
	ReelURL      string    `json:"reel_url" db:"reel_url"`
	Status       string    `json:"status" db:"status"`
	ErrorMessage string    `json:"error_message" db:"error_message"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	CompletedAt  time.Time `json:"completed_at" db:"completed_at"`
}