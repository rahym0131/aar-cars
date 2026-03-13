package db

import (
	class2 "cars/internal/admin/class"
	"cars/pkg/logging"
	"context"
	"fmt"

	"github.com/jackc/pgx/v4/pgxpool"
)

type repository struct {
	client *pgxpool.Pool
	logger *logging.Logger
}

func NewRepository(client *pgxpool.Pool, logger *logging.Logger) class2.Repository {
	return &repository{
		client: client,
		logger: logger,
	}
}

func (r *repository) AddClass(ctx context.Context, user class2.AddClass) (string, error) {
	if user.UUID == "" {
		var uuid string
		q := `insert into class(name, model_id)
values ($1, $2) returning uuid`
		err := r.client.QueryRow(ctx, q, user.Name, user.ModelId).Scan(&uuid)
		if err != nil {
			fmt.Println(err)
		}
		return uuid, nil
	} else {
		var uuid string
		q1 := `update class set (name, model_id) = ($1, $2) where uuid = $3 returning uuid`
		err := r.client.QueryRow(ctx, q1, user.Name, user.ModelId, user.UUID).Scan(&uuid)
		if err != nil {
			fmt.Println(err)
		}
		return uuid, nil
	}
}

func (r *repository) GetClass(ctx context.Context) ([]class2.GetClass, error) {
	var listsGet []class2.GetClass
	q := `SELECT 
    c.uuid, 
    c.name,
    model_id,
    m.name
FROM class c 
LEFT JOIN model m ON c.model_id = m.uuid
ORDER BY uuid`

	rows, err := r.client.Query(ctx, q)
	if err != nil {
		fmt.Println("error", err)
	}
	defer rows.Close()

	for rows.Next() {
		var result class2.GetClass
		err = rows.Scan(&result.UUID, &result.Name, &result.ModelId, &result.ModelName)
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

func (r *repository) DeleteClass(ctx context.Context, uuid class2.Delete) (string, error) {
	q := `delete from class where uuid=$1 returning uuid`
	_, err := r.client.Exec(ctx, q, uuid.UUID)
	if err != nil {
		return "", err
	}
	return uuid.UUID, nil
}
