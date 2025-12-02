package dto

type AddAnswerRequest struct {
	QuestionId int    `json:"question_id"`
	UserId     string `json:"user_id"`
	Text       string `json:"text"`
}
