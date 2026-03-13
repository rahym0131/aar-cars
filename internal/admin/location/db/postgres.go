package db

import (
	location2 "cars/internal/admin/location"
	"cars/pkg/logging"
	"context"
	"fmt"

	"github.com/jackc/pgx/v4/pgxpool"
)

type repository struct {
	client *pgxpool.Pool
	logger *logging.Logger
}

func NewRepository(client *pgxpool.Pool, logger *logging.Logger) location2.Repository {
	return &repository{
		client: client,
		logger: logger,
	}
}

func (r *repository) AddLocation(ctx context.Context, user location2.AddLocation) (string, error) {
	if user.UUID == "" {
		var uuid string
		q := `insert into location(name)
values ($1) returning uuid`
		err := r.client.QueryRow(ctx, q, user.Name).Scan(&uuid)
		if err != nil {
			fmt.Println(err)
		}
		return uuid, nil
	} else {
		var uuid string
		q1 := `update location set name = $1 where uuid = $2 returning uuid`
		err := r.client.QueryRow(ctx, q1, user.Name, user.UUID).Scan(&uuid)
		if err != nil {
			fmt.Println(err)
		}
		return uuid, nil
	}
}

func (r *repository) GetLocation(ctx context.Context) ([]location2.GetLocation, error) {
	var listsGet []location2.GetLocation
	q := `SELECT uuid, name FROM location ORDER BY uuid`

	rows, err := r.client.Query(ctx, q)
	if err != nil {
		fmt.Println("error", err)
	}
	defer rows.Close()

	for rows.Next() {
		var result location2.GetLocation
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

func (r *repository) DeleteLocation(ctx context.Context, uuid location2.Delete) (string, error) {
	q := `delete from location where uuid=$1 returning uuid`
	_, err := r.client.Exec(ctx, q, uuid.UUID)
	if err != nil {
		return "", err
	}
	return uuid.UUID, nil
}
