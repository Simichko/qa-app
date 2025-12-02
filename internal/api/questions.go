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

func (this *ApiController) GetQuestions(
	writer http.ResponseWriter,
	request *http.Request,
) {
	questions := this.repository.GetQuestions()

	this.jsonEncode(writer, questions)
}

func (this *ApiController) GetQuestion(
	writer http.ResponseWriter,
	request *http.Request,
) {
	id, err := strconv.Atoi(request.PathValue("id"))

	if err != nil {
		fmt.Fprintln(writer, err)
		return
	}

	question, err := this.repository.GetQuestion(id)

	if err != nil {
		fmt.Fprintln(writer, err)
		return
	}

	this.jsonEncode(writer, question)
}

func (this *ApiController) AddQuestion(
	writer http.ResponseWriter,
	request *http.Request,
) {
	decoder := json.NewDecoder(request.Body)

	var questionRequest dto.AddQuestionRequest
	err := decoder.Decode(&questionRequest)

	if err != nil {
		fmt.Fprintln(writer, err)
		return
	}

	question := models.Question{
		Id:        0,
		Text:      questionRequest.Text,
		CreatedAt: time.Now(),
	}

	question, err = this.repository.AddQuestion(question)

	if err != nil {
		fmt.Fprintln(writer, err)
		return
	}

	this.jsonEncode(writer, question)
}

func (this *ApiController) DeleteQuestion(
	writer http.ResponseWriter,
	request *http.Request,
) {
	id, err := strconv.Atoi(request.PathValue("id"))

	if err != nil {
		fmt.Fprintln(writer, err)
		return
	}

	this.repository.DeleteQuestion(id)
}
