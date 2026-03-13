package db

import (
	"cars/internal/admin/slider"
	"cars/pkg/logging"
	"context"
	"fmt"

	"github.com/jackc/pgx/v4/pgxpool"
)

type repository struct {
	client *pgxpool.Pool
	logger *logging.Logger
}

func NewRepository(client *pgxpool.Pool, logger *logging.Logger) slider.Repository {
	return &repository{
		client: client,
		logger: logger,
	}
}
func (r *repository) AddSlider(ctx context.Context, user slider.AddSlider) (string, error) {
	if user.UUID == "" {
		var uuid string
		q := `insert into slider (image)
		values($1) returning uuid`
		err := r.client.QueryRow(ctx, q, user.Image).Scan(&uuid)
		if err != nil {
			fmt.Println(err)
		}
		return uuid, nil

	} else {
		var path string
		q := `select image from slider where uuid=$1`
		err := r.client.QueryRow(ctx, q, user.UUID).Scan(&path)
		if err != nil {
			fmt.Println(err)
		}
		return path, nil
	}
}
func (r repository) GetSlider(ctx context.Context) ([]slider.GetSlider, error) {
	var listsGet []slider.GetSlider
	q := `select uuid, image from slider order by created_at`

	rows, err := r.client.Query(ctx, q)
	if err != nil {
		fmt.Println("error", err)
	}
	for rows.Next() {
		var list slider.GetSlider
		err = rows.Scan(&list.UUID, &list.Image)
		if err != nil {
			fmt.Println("Getslider scan => ", err)
		}
		listsGet = append(listsGet, list)
	}
	return listsGet, nil
}

func (r *repository) DeleteSlider(ctx context.Context, uuid slider.Delete) (string, error) {
	var path string
	q := `delete from slider where uuid=$1 returning uuid`
	err := r.client.QueryRow(ctx, q, uuid.UUID).Scan(&path)
	if err != nil {
		return "", err
	}

	return path, nil
}
