package migrations

import (
	"context"
	"database/sql"
	"qa-app/internal/data"
	"qa-app/internal/env"
	"qa-app/shared/models"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigrationContext(upAddQaTables, downAddQaTables)
}

func upAddQaTables(ctx context.Context, tx *sql.Tx) error {
	// This code is executed when the migration is applied.
	db, err := data.ConnectToDatabase(env.GetConnectionString())
	if err != nil {
		return err
	}

	migrator := db.Migrator()
	migrator.CreateTable(&models.Question{})
	migrator.CreateTable(&models.Answer{})

	return nil
}

func downAddQaTables(ctx context.Context, tx *sql.Tx) error {
	// This code is executed when the migration is rolled back.
	db, err := data.ConnectToDatabase(env.GetConnectionString())
	if err != nil {
		return err
	}

	migrator := db.Migrator()
	migrator.DropTable(&models.Question{})
	migrator.DropTable(&models.Answer{})

	return nil
}
