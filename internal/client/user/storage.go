package user

import (
	"context"
)

type Repository interface {
	GetCar(ctx context.Context) ([]GetCar, error)
	GetCarID(ctx context.Context, list GetCarID) (GetCarID, error)
	GetCarCounter(ctx context.Context) (GetCarCounter, error)
	GetSlider(ctx context.Context) ([]GetSlider, error)
}
