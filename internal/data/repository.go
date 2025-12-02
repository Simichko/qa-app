package data

import "qa-app/shared/models"

type Question = models.Question
type Answer = models.Answer

type IRepository interface {
	GetQuestions() []Question
	GetQuestion(id int) (Question, error)
	AddQuestion(question Question) (Question, error)
	DeleteQuestion(id int)

	GetAnswer(id int) (Answer, error)
	AddAnswer(answer Answer) (Answer, error)
	DeleteAnswer(id int)
}
