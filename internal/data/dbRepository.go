package data

import (
	"context"
	"qa-app/internal/env"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Context = context.Context

type DbRepository struct {
	db  *gorm.DB
	ctx Context
}

func NewDbRepository(ctx Context) (*DbRepository, error) {
	dsn := env.GetConnectionString()
	db, err := ConnectToDatabase(dsn)
	if err != nil {
		return &DbRepository{}, err
	}

	db = db.WithContext(ctx)

	repository := &DbRepository{
		db:  db,
		ctx: ctx,
	}

	return repository, nil
}

func ConnectToDatabase(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	return db, err
}

func (this *DbRepository) GetQuestions() []Question {
	var questions []Question
	this.db.Find(&questions)
	return questions
}

func (this *DbRepository) GetQuestion(id int) (Question, error) {
	var question Question
	result := this.db.Preload(clause.Associations).First(&question, id)
	return question, result.Error
}

func (this *DbRepository) AddQuestion(question Question) (Question, error) {
	result := this.db.Create(&question)

	return question, result.Error
}

func (this *DbRepository) DeleteQuestion(id int) {
	this.db.Delete(&Question{}, id)
}

func (this *DbRepository) GetAnswer(id int) (Answer, error) {
	var answer Answer
	result := this.db.Find(&answer, id)
	return answer, result.Error
}

func (this *DbRepository) AddAnswer(answer Answer) (Answer, error) {
	result := this.db.Create(&answer)

	return answer, result.Error
}

func (this *DbRepository) DeleteAnswer(id int) {
	this.db.Delete(&Answer{}, id)
}
