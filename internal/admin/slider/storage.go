package slider

import "context"

type Repository interface {
	AddSlider(ctx context.Context, user AddSlider) (string, error)
	GetSlider(ctx context.Context) ([]GetSlider, error)
	DeleteSlider(ctx context.Context, uuid Delete) (string, error)
}
