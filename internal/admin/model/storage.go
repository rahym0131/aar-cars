package model

import "context"

type Repository interface {
	AddModel(ctx context.Context, user AddModel) (string, error)
	GetModel(ctx context.Context) ([]GetModel, error)
	DeleteModel(ctx context.Context, uuid Delete) (string, error)
}
