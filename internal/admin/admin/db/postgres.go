package db

import (
	admin2 "cars/internal/admin/admin"
	"cars/pkg/client/postgresql"
	"cars/pkg/logging"
	"context"
	"fmt"
	"github.com/jackc/pgx/v4"
)

type repository struct {
	client postgresql.Client
	logger *logging.Logger
}

func NewRepository(client postgresql.Client, logger *logging.Logger) admin2.Repository {
	return &repository{
		client: client,
		logger: logger,
	}
}

func (r repository) GetUserData(ctx context.Context, email string) (admin2.GetUserData, error) {
	var result admin2.GetUserData

	q := `
	 Select 
	 	uuid, username, password
	 from admin
	 	where username = $1;
	`
	err := r.client.QueryRow(ctx, q, email).Scan(&result.UUID, &result.Username, &result.Password)
	result.Type = "admin"
	if err != nil && err.Error() != pgx.ErrNoRows.Error() {
		fmt.Println("GetWorkerData postgres err:   ", err)
		return result, err
	}
	if result.UUID == "" {
		q := `
	 Select 
	 	uuid, username, password
	 from admin
	 	where username = $1
	`
		err := r.client.QueryRow(ctx, q, email).Scan(&result.UUID, &result.Username, &result.Password)
		result.Type = "user"
		if err != nil && err.Error() != pgx.ErrNoRows.Error() {
			fmt.Println("GetAdminData postgres err:   ", err)
			return result, err
		}
	}
	return result, nil
}
