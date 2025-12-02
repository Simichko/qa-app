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

func (this *ApiController) AddAnswer(
	writer http.ResponseWriter,
	request *http.Request,
) {
	decoder := json.NewDecoder(request.Body)

	var answerRequest dto.AddAnswerRequest
	err := decoder.Decode(&answerRequest)

	if err != nil {
		http.Error(writer, err.Error(), http.StatusBadRequest)
		return
	}

	answer := models.Answer{
		Id:         0,
		QuestionId: answerRequest.QuestionId,
		UserId:     answerRequest.UserId,
		Text:       answerRequest.Text,
		CreatedAt:  time.Now(),
	}

	answer, err = this.repository.AddAnswer(answer)

	if err != nil {
		writer.WriteHeader(http.StatusBadRequest)
		fmt.Fprintln(writer, err)
		return
	}

	this.jsonEncode(writer, answer)
}

func (this *ApiController) GetAnswer(
	writer http.ResponseWriter,
	request *http.Request,
) {
	id, err := strconv.Atoi(request.PathValue("id"))

	if err != nil {
		http.Error(writer, err.Error(), http.StatusBadRequest)
		return
	}

	answer, err := this.repository.GetAnswer(id)

	if err != nil {
		fmt.Fprintln(writer, err)
		return
	}

	this.jsonEncode(writer, answer)
}

func (this *ApiController) DeleteAnswer(
	writer http.ResponseWriter,
	request *http.Request,
) {
	id, err := strconv.Atoi(request.PathValue("id"))

	if err != nil {
		http.Error(writer, err.Error(), http.StatusBadRequest)
		return
	}

	this.repository.DeleteAnswer(id)
}
