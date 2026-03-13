package car

import "context"

type Repository interface {
	AddCar(ctx context.Context, user AddCar) (string, error)
	GetCar(ctx context.Context) ([]GetCar, error)
	DeleteCar(ctx context.Context, uuid Delete) (string, error)
}
