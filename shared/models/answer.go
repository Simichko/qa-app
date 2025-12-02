package models

import "time"

type Answer struct {
	id          int
	question_id int
	user_id     string
	text        string
	created_at  time.Time
}
