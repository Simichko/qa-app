package main

import (
	"context"
	"qa-app/internal/api"
	"qa-app/internal/app"
	"qa-app/internal/data"
	"qa-app/internal/env"
	_ "qa-app/migrations"
)

func main() {
	app := app.New()

	app.ConfigureDB(env.GetConnectionString())

	factory := data.NewFactory(
		func(ctx context.Context) (data.IRepository, error) {
			return data.NewDbRepository(ctx)
		},
	)

	api := api.New(factory)

	app.HandleFunc("GET /questions/", api.GetQuestions)
	app.HandleFunc("POST /questions/", api.AddQuestion)
	app.HandleFunc("GET /questions/{id}", api.GetQuestion)
	app.HandleFunc("DELETE /questions/{id}", api.DeleteQuestion)

	app.HandleFunc("POST /questions/{id}/answers/", api.AddAnswer)
	app.HandleFunc("GET /answers/{id}", api.GetAnswer)
	app.HandleFunc("DELETE /answers/{id}", api.DeleteAnswer)

	app.Run()
}
