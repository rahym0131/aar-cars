package class

import "context"

type Repository interface {
	AddClass(ctx context.Context, user AddClass) (string, error)
	GetClass(ctx context.Context) ([]GetClass, error)
	DeleteClass(ctx context.Context, uuid Delete) (string, error)
}
