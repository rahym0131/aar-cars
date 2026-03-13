package brand

import "context"

type Repository interface {
	AddBrand(ctx context.Context, user AddBrand) (string, error)
	GetBrand(ctx context.Context) ([]GetBrand, error)
	DeleteBrand(ctx context.Context, uuid Delete) (string, error)
}
