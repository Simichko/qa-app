package app

import (
	"qa-app/internal/data"

	"github.com/pressly/goose/v3"
)

func (app *app) ConfigureDB(dbConnString string) {
	db, err := data.ConnectToDatabase(dbConnString)

	if err != nil {
		panic(err)
	}

	if err := goose.SetDialect("postgres"); err != nil {
		panic(err)
	}

	sqlDb, err := db.DB()

	if err != nil {
		panic(err)
	}

	if err := goose.Up(sqlDb, "migrations"); err != nil {
		panic(err)
	}
}
