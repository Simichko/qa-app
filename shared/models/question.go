package models

import (
	"time"
)

type Question struct {
	id         int
	text       string
	created_at time.Time
}
