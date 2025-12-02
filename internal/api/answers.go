package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"qa-app/internal/api/dto"
	"qa-app/shared/models"
	"strconv"
	"time"
)

func (this *Controller) AddAnswer(w ResponseWriter, req *Request) {
	ctx := req.Context()
	decoder := json.NewDecoder(req.Body)

	var answerRequest dto.AddAnswerRequest
	err := decoder.Decode(&answerRequest)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	answer := models.Answer{
		Id:         0,
		QuestionId: answerRequest.QuestionId,
		UserId:     answerRequest.UserId,
		Text:       answerRequest.Text,
		CreatedAt:  time.Now(),
	}

	repository, err := this.getRepository(ctx, w)

	if err != nil {
		return
	}

	answer, err = repository.AddAnswer(answer)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintln(w, err)
		return
	}

	this.jsonEncode(w, answer)
}

func (this *Controller) GetAnswer(w ResponseWriter, req *Request) {
	ctx := req.Context()
	id, err := strconv.Atoi(req.PathValue("id"))

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	repository, err := this.getRepository(ctx, w)
	if err != nil {
		return
	}

	answer, err := repository.GetAnswer(id)

	if err != nil {
		fmt.Fprintln(w, err)
		return
	}

	this.jsonEncode(w, answer)
}

func (this *Controller) DeleteAnswer(w ResponseWriter, req *Request) {
	ctx := req.Context()

	id, err := strconv.Atoi(req.PathValue("id"))

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	repository, err := this.getRepository(ctx, w)
	if err != nil {
		return
	}

	repository.DeleteAnswer(id)
}
