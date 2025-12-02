package api

import (
	"encoding/json"
	"fmt"
	"qa-app/internal/api/dto"
	"qa-app/shared/models"
	"strconv"
	"time"
)

func (this *Controller) GetQuestions(w ResponseWriter, req *Request) {
	ctx := req.Context()

	repository, err := this.getRepository(ctx, w)
	if err != nil {
		return
	}

	questions := repository.GetQuestions()

	this.jsonEncode(w, questions)
}

func (this *Controller) GetQuestion(w ResponseWriter, req *Request) {
	ctx := req.Context()

	id, err := strconv.Atoi(req.PathValue("id"))

	if err != nil {
		fmt.Fprintln(w, err)
		return
	}

	repository, err := this.getRepository(ctx, w)
	if err != nil {
		return
	}

	question, err := repository.GetQuestion(id)

	if err != nil {
		fmt.Fprintln(w, err)
		return
	}

	this.jsonEncode(w, question)
}

func (this *Controller) AddQuestion(w ResponseWriter, req *Request) {
	ctx := req.Context()

	decoder := json.NewDecoder(req.Body)

	var questionRequest dto.AddQuestionRequest
	err := decoder.Decode(&questionRequest)

	if err != nil {
		fmt.Fprintln(w, err)
		return
	}

	question := models.Question{
		Id:        0,
		Text:      questionRequest.Text,
		CreatedAt: time.Now(),
	}

	repository, err := this.getRepository(ctx, w)
	if err != nil {
		return
	}

	question, err = repository.AddQuestion(question)

	if err != nil {
		fmt.Fprintln(w, err)
		return
	}

	this.jsonEncode(w, question)
}

func (this *Controller) DeleteQuestion(w ResponseWriter, req *Request) {
	ctx := req.Context()

	id, err := strconv.Atoi(req.PathValue("id"))

	if err != nil {
		fmt.Fprintln(w, err)
		return
	}

	repository, err := this.getRepository(ctx, w)
	if err != nil {
		return
	}

	repository.DeleteQuestion(id)
}
