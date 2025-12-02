package data

import "context"

type repositoryHandler = func(context.Context) (IRepository, error)

type RepositoryFactory struct {
	handler repositoryHandler
}

func NewFactory(handler repositoryHandler) *RepositoryFactory {
	return &RepositoryFactory{
		handler: handler,
	}
}

func (f *RepositoryFactory) GetRepository(ctx Context) (IRepository, error) {
	return f.handler(ctx)
}
