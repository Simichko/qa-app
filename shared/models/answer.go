package models

import (
	"time"

	"github.com/google/uuid"
)

type Answer struct {
	Id         int       `json:"id"`
	QuestionId int       `json:"question_id"`
	UserId     uuid.UUID `json:"user_id" gorm:"type:uuid;default:gen_random_uuid()"`
	Text       string    `json:"text"`
	CreatedAt  time.Time `json:"created_at"`
}
