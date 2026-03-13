package db

import (
	brand2 "cars/internal/admin/brand"
	"cars/pkg/logging"
	"context"
	"fmt"

	"github.com/jackc/pgx/v4/pgxpool"
)

type repository struct {
	client *pgxpool.Pool
	logger *logging.Logger
}

func NewRepository(client *pgxpool.Pool, logger *logging.Logger) brand2.Repository {
	return &repository{
		client: client,
		logger: logger,
	}
}

func (r *repository) AddBrand(ctx context.Context, user brand2.AddBrand) (string, error) {
	if user.UUID == "" {
		var uuid string
		q := `insert into brand(name)
values ($1) returning uuid`
		err := r.client.QueryRow(ctx, q, user.Name).Scan(&uuid)
		if err != nil {
			fmt.Println(err)
		}
		return uuid, nil
	} else {
		var uuid string
		q1 := `update brand set name = $1 where uuid = $2 returning uuid`
		err := r.client.QueryRow(ctx, q1, user.Name, user.UUID).Scan(&uuid)
		if err != nil {
			fmt.Println(err)
		}
		return uuid, nil
	}
}

func (r *repository) GetBrand(ctx context.Context) ([]brand2.GetBrand, error) {
	var listsGet []brand2.GetBrand
	q := `SELECT uuid, name FROM brand ORDER BY uuid`

	rows, err := r.client.Query(ctx, q)
	if err != nil {
		fmt.Println("error", err)
	}
	defer rows.Close()

	for rows.Next() {
		var result brand2.GetBrand
		err = rows.Scan(&result.UUID, &result.Name)
		if err := rows.Err(); err != nil {
			fmt.Println("Get rows scan => ", err)
		}
		listsGet = append(listsGet, result)
	}
	if err := rows.Err(); err != nil {
		fmt.Println("Get rows error => ", err)
	}
	return listsGet, nil
}

func (r *repository) DeleteBrand(ctx context.Context, uuid brand2.Delete) (string, error) {
	q := `delete from brand where uuid=$1 returning uuid`
	_, err := r.client.Exec(ctx, q, uuid.UUID)
	if err != nil {
		return "", err
	}
	return uuid.UUID, nil
}
