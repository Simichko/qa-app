package data

import (
	"errors"
	"fmt"
)

type InMemmoryRepository struct {
	questions []Question
	answers   []Answer
}

func (r *InMemmoryRepository) GetQuestions() []Question {
	return r.questions
}

func (r *InMemmoryRepository) GetQuestion(id int) (Question, error) {
	for _, question := range r.questions {
		if question.Id == id {

			answers := make([]Answer, 0)

			for _, answer := range r.answers {
				if answer.QuestionId == question.Id {
					answers = append(answers, answer)
				}
			}

			question.Answers = answers

			return question, nil
		}
	}

	errMsg := fmt.Sprintf("Question #%d not found", id)
	return Question{}, errors.New(errMsg)
}

func (r *InMemmoryRepository) AddQuestion(q Question) (Question, error) {
	nextId := 0

	for _, question := range r.questions {
		if question.Id >= nextId {
			nextId = question.Id
		}
	}

	nextId++

	q = Question{
		Id:        nextId,
		Text:      q.Text,
		CreatedAt: q.CreatedAt,
	}

	r.questions = append(r.questions, q)

	return q, nil
}

func (r *InMemmoryRepository) DeleteQuestion(id int) {
	deletedQuestion := Question{}

	questions := make([]Question, 0, len(r.questions))

	for _, question := range r.questions {
		if question.Id != id {
			questions = append(questions, question)
		} else {
			deletedQuestion = question
		}
	}

	answers := make([]Answer, 0)

	for _, answer := range r.answers {
		if answer.QuestionId != deletedQuestion.Id {
			answers = append(answers, answer)
		}
	}

	r.questions = questions
	r.answers = answers
}

func (r *InMemmoryRepository) GetAnswer(id int) (Answer, error) {
	for _, answer := range r.answers {
		if answer.Id == id {
			return answer, nil
		}
	}

	errMsg := fmt.Sprintf("Answer #%d not found", id)
	return Answer{}, errors.New(errMsg)
}

func (r *InMemmoryRepository) AddAnswer(answer Answer) (Answer, error) {
	nextId := 0

	for _, a := range r.answers {
		if a.Id >= nextId {
			nextId = a.Id
		}
	}

	nextId++

	_, err := r.GetQuestion(answer.QuestionId)
	if err != nil {
		return Answer{}, err
	}

	answer = Answer{
		Id:         nextId,
		QuestionId: answer.QuestionId,
		UserId:     answer.UserId,
		Text:       answer.Text,
		CreatedAt:  answer.CreatedAt,
	}

	r.answers = append(r.answers, answer)

	return answer, nil
}

func (r *InMemmoryRepository) DeleteAnswer(id int) {
	for i, answer := range r.answers {
		if answer.Id == id {
			r.answers = remove(r.answers, i)
			break
		}
	}
}

func remove[T any](data []T, i int) []T {
	data[i] = data[len(data)-1]
	return data[:len(data)-1]
}
