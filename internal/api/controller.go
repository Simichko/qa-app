package api

import (
	"encoding/json"
	"io"
	"qa-app/internal/data"
)

type ApiController struct {
	repository data.IRepository
}

func New(repository data.IRepository) *ApiController {

	return &ApiController{
		repository: repository,
	}
}

func (this *ApiController) jsonEncode(writer io.Writer, data any) {
	encoder := json.NewEncoder(writer)
	encoder.SetIndent("", " ")
	encoder.Encode(data)
}
