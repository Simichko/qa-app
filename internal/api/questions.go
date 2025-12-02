package api

import (
	"fmt"
	"net/http"
)

func GetQuestions(writer http.ResponseWriter, request *http.Request) {
	fmt.Fprintf(writer, "Try get all questions...\n")
}

func GetQuestion(writer http.ResponseWriter, request *http.Request) {
	fmt.Fprintf(writer, "Get question\n")
}

func CreateQuestion(writer http.ResponseWriter, request *http.Request) {
	fmt.Fprintf(writer, "Create new question\n")
}

func DeleteQuestion(writer http.ResponseWriter, request *http.Request) {
	fmt.Fprintf(writer, "Delete question\n")
}
