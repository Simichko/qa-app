package main

import (
	"qa-app/internal/api"
	"qa-app/internal/app"
	"qa-app/internal/data"
)

func main() {
	app := app.New()

	api := api.New(data.DefaultMemmoryRepository)

	app.HandleFunc("GET /questions/", api.GetQuestions)
	app.HandleFunc("POST /questions/", api.AddQuestion)
	app.HandleFunc("GET /questions/{id}", api.GetQuestion)
	app.HandleFunc("DELETE /questions/{id}", api.DeleteQuestion)

	app.HandleFunc("POST /questions/{id}/answers/", api.AddAnswer)
	app.HandleFunc("GET /answers/{id}", api.GetAnswer)
	app.HandleFunc("DELETE /answers/{id}", api.DeleteAnswer)

	app.Run()
}
