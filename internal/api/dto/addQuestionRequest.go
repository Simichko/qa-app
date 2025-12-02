package dto

import "time"

type AddQuestionRequest struct {
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`
}
