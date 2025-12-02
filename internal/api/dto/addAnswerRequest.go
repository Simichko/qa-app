package dto

import "github.com/google/uuid"

type AddAnswerRequest struct {
	QuestionId int       `json:"question_id"`
	UserId     uuid.UUID `json:"user_id"`
	Text       string    `json:"text"`
}
