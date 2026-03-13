package db

import (
	model2 "cars/internal/admin/model"
	"cars/pkg/logging"
	"context"
	"fmt"

	"github.com/jackc/pgx/v4/pgxpool"
)

type repository struct {
	client *pgxpool.Pool
	logger *logging.Logger
}

func NewRepository(client *pgxpool.Pool, logger *logging.Logger) model2.Repository {
	return &repository{
		client: client,
		logger: logger,
	}
}

func (r *repository) AddModel(ctx context.Context, user model2.AddModel) (string, error) {
	if user.UUID == "" {
		var uuid string
		q := `insert into model(name, brand_id)
values ($1, $2) returning uuid`
		err := r.client.QueryRow(ctx, q, user.Name, user.BrandId).Scan(&uuid)
		if err != nil {
			fmt.Println(err)
		}
		return uuid, nil
	} else {
		var uuid string
		q1 := `update model set (name, brand_id) = ($1, $2) where uuid = $3 returning uuid`
		err := r.client.QueryRow(ctx, q1, user.Name, user.BrandId, user.UUID).Scan(&uuid)
		if err != nil {
			fmt.Println(err)
		}
		return uuid, nil
	}
}

func (r *repository) GetModel(ctx context.Context) ([]model2.GetModel, error) {
	var listsGet []model2.GetModel
	q := `SELECT 
    m.uuid, 
    m.name,
    brand_id,
    b.name
FROM model m 
LEFT JOIN brand b ON m.brand_id = b.uuid
ORDER BY uuid`

	rows, err := r.client.Query(ctx, q)
	if err != nil {
		fmt.Println("error", err)
	}
	defer rows.Close()

	for rows.Next() {
		var result model2.GetModel
		err = rows.Scan(&result.UUID, &result.Name, &result.BrandId, &result.BrandName)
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

func (r *repository) DeleteModel(ctx context.Context, uuid model2.Delete) (string, error) {
	q := `delete from model where uuid=$1 returning uuid`
	_, err := r.client.Exec(ctx, q, uuid.UUID)
	if err != nil {
		return "", err
	}
	return uuid.UUID, nil
}
