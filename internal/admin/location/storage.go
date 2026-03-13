package location

import "context"

type Repository interface {
	AddLocation(ctx context.Context, user AddLocation) (string, error)
	GetLocation(ctx context.Context) ([]GetLocation, error)
	DeleteLocation(ctx context.Context, uuid Delete) (string, error)
}
