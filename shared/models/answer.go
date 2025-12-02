package models

import "time"

type Answer struct {
	Id         int       `json:"id"`
	QuestionId int       `json:"question_id"`
	UserId     string    `json:"user_id"`
	Text       string    `json:"text"`
	CreatedAt  time.Time `json:"created_at"`
}
