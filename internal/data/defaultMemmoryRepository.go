package data

import (
	"time"

	"github.com/google/uuid"
)

var DefaultMemmoryRepository = &InMemmoryRepository{
	questions: []Question{
		{
			Id:        1,
			Text:      "2+2=?",
			CreatedAt: GetDate(2025, 1, 1),
		},
		{
			Id:        2,
			Text:      "2+3=?",
			CreatedAt: GetDate(2025, 2, 2),
		},
		{
			Id:        3,
			Text:      "2+4=?",
			CreatedAt: GetDate(2025, 3, 3),
		},
	},
	answers: []Answer{
		{
			Id:         1,
			QuestionId: 1,
			UserId:     uuid.NewString(),
			Text:       "4",
			CreatedAt:  GetDate(2025, 1, 2),
		},
		{
			Id:         2,
			QuestionId: 1,
			UserId:     uuid.NewString(),
			Text:       "5",
			CreatedAt:  GetDate(2025, 1, 3),
		},
		{
			Id:         3,
			QuestionId: 2,
			UserId:     uuid.NewString(),
			Text:       "6",
			CreatedAt:  GetDate(2025, 2, 5),
		},
		{
			Id:         4,
			QuestionId: 2,
			UserId:     uuid.NewString(),
			Text:       "5",
			CreatedAt:  GetDate(2025, 2, 8),
		},
		{
			Id:         5,
			QuestionId: 2,
			UserId:     uuid.NewString(),
			Text:       "2",
			CreatedAt:  GetDate(2025, 2, 9),
		},
	},
}

func GetDate(years int, months int, days int) time.Time {
	start := time.Time{}

	return start.AddDate(years-1, months-1, days-1)

}
