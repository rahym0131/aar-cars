package admin

import "context"

type Repository interface {
	GetUserData(ctx context.Context, login string) (GetUserData, error)
}
