package main

import (
	"net/http"
	"qa-app/internal/api"
	"qa-app/internal/app"
)

func main() {
	app := app.New()
	app.Configure(func(s *http.Server) {
		s.Addr = ":8080"
	})

	app.HandleFunc("GET /questions/", api.GetQuestions)
	app.HandleFunc("POST /questions/", api.CreateQuestion)
	app.HandleFunc("GET /questions/{id}", api.GetAnswer)
	app.HandleFunc("DELETE /questions/{id}", api.DeleteQuestion)

	app.HandleFunc("POST /questions/{id}/answers/", api.AddAnswer)
	app.HandleFunc("GET /answers/{id}", api.GetAnswer)
	app.HandleFunc("DELETE /answers/{id}", api.DeleteAnswer)

	app.Run()
}
