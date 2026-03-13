package drive

import "context"

type Repository interface {
	AddDrive(ctx context.Context, user AddDrive) (string, error)
	GetDrive(ctx context.Context) ([]GetDrive, error)
	DeleteDrive(ctx context.Context, uuid Delete) (string, error)
}
