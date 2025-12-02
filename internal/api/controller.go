package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"qa-app/internal/data"
)

type Request = http.Request
type ResponseWriter = http.ResponseWriter

type RepositoryFactory = data.RepositoryFactory

type Controller struct {
	repositoryFactory *RepositoryFactory
}

func New(factory *RepositoryFactory) *Controller {
	return &Controller{
		repositoryFactory: factory,
	}
}

func (this *Controller) jsonEncode(writer io.Writer, data any) {
	encoder := json.NewEncoder(writer)
	encoder.SetIndent("", " ")
	encoder.Encode(data)
}

func (this *Controller) getRepository(
	ctx context.Context,
	w ResponseWriter,
) (data.IRepository, error) {
	factory := this.repositoryFactory
	repository, err := factory.GetRepository(ctx)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

	return repository, err
}
