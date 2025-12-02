package api

import (
	"fmt"
	"net/http"
)

func AddAnswer(writer http.ResponseWriter, request *http.Request) {
	fmt.Fprintln(writer, "Add answer")
}

func GetAnswer(writer http.ResponseWriter, request *http.Request) {
	fmt.Fprintln(writer, "Get answer")
}

func DeleteAnswer(writer http.ResponseWriter, request *http.Request) {
	fmt.Fprintln(writer, "Delete answer")
}
