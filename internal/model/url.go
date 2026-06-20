package model

import "time"

type URL struct {
	ID           int64     `json:"id"`
	ShortCode    string    `json:"short_code"`
	OriginalCode string    `json:"original_code"`
	CreatedAt    time.Time `json:"created_at"`
}
