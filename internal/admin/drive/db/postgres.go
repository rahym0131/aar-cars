package db

import (
	drive2 "cars/internal/admin/drive"
	"cars/pkg/logging"
	"context"
	"fmt"

	"github.com/jackc/pgx/v4/pgxpool"
)

type repository struct {
	client *pgxpool.Pool
	logger *logging.Logger
}

func NewRepository(client *pgxpool.Pool, logger *logging.Logger) drive2.Repository {
	return &repository{
		client: client,
		logger: logger,
	}
}

func (r *repository) AddDrive(ctx context.Context, user drive2.AddDrive) (string, error) {
	if user.UUID == "" {
		var uuid string
		q := `insert into drive(name)
values ($1) returning uuid`
		err := r.client.QueryRow(ctx, q, user.Name).Scan(&uuid)
		if err != nil {
			fmt.Println(err)
		}
		return uuid, nil
	} else {
		var uuid string
		q1 := `update drive set name = $1 where uuid = $2 returning uuid`
		err := r.client.QueryRow(ctx, q1, user.Name, user.UUID).Scan(&uuid)
		if err != nil {
			fmt.Println(err)
		}
		return uuid, nil
	}
}

func (r *repository) GetDrive(ctx context.Context) ([]drive2.GetDrive, error) {
	var listsGet []drive2.GetDrive
	q := `SELECT uuid, name FROM drive ORDER BY uuid`

	rows, err := r.client.Query(ctx, q)
	if err != nil {
		fmt.Println("error", err)
	}
	defer rows.Close()

	for rows.Next() {
		var result drive2.GetDrive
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

func (r *repository) DeleteDrive(ctx context.Context, uuid drive2.Delete) (string, error) {
	q := `delete from drive where uuid=$1 returning uuid`
	_, err := r.client.Exec(ctx, q, uuid.UUID)
	if err != nil {
		return "", err
	}
	return uuid.UUID, nil
}
