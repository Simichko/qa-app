package models

import (
	"encoding/json"
	"io"
	"time"
)

type Question struct {
	Id        int       `json:"id"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`
	Answers   []Answer  `json:"answers,omitempty"`
}

func (question *Question) JsonEncode(writer io.Writer) {
	encoder := json.NewEncoder(writer)
	encoder.SetIndent("", " ")
	encoder.Encode(question)
}
