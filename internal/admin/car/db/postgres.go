package db

import (
	"cars/internal/admin/car"
	"cars/pkg/logging"
	"context"
	"fmt"

	"github.com/jackc/pgx/v4/pgxpool"
)

type repository struct {
	client *pgxpool.Pool
	logger *logging.Logger
}

func NewRepository(client *pgxpool.Pool, logger *logging.Logger) car.Repository {
	return &repository{
		client: client,
		logger: logger,
	}
}

func (r *repository) AddCar(ctx context.Context, user car.AddCar) (string, error) {
	var uuid string
	q := `insert into car(brand_id, model_id, class_id, year, motor, odometer, drive_id, vin_code, price,
                location_id, phone_number, change, credit, main_photo, photos, damaged_photos, description)
values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17) returning uuid`
	err := r.client.QueryRow(ctx, q, user.BrandId, user.ModelId, user.ClassId, user.Year, user.Motor, user.Odometer,
		user.DriveId, user.VinCode, user.Price, user.LocationId, user.PhoneNumber, user.Change, user.Credit,
		user.MainPhoto, user.Photos, user.DamagedPhotos, user.Description).Scan(&uuid)
	if err != nil {
		fmt.Println(err)
	}
	return uuid, nil
}

func (r *repository) GetCar(ctx context.Context) ([]car.GetCar, error) {
	var listsGet []car.GetCar
	q := `SELECT 
    c.uuid, 
    c.brand_id,
    b.name,
    model_id,
    m.name,
    year,
    price,
    location_id,
    l.name,
    main_photo
FROM 
    car c
LEFT JOIN 
brand  b on c.brand_id = b.uuid
LEFT JOIN 
model  m on c.model_id = m.uuid
LEFT JOIN 
location l on c.location_id = l.uuid
ORDER BY uuid`

	rows, err := r.client.Query(ctx, q)
	if err != nil {
		fmt.Println("error", err)
	}
	defer rows.Close()

	for rows.Next() {
		var result car.GetCar
		err = rows.Scan(&result.UUID, &result.BrandId, &result.BrandName, &result.ModelId, &result.ModelName,
			&result.Year, &result.Price, &result.LocationId, &result.LocationName, &result.MainPhoto)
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

func (r *repository) DeleteCar(ctx context.Context, uuid car.Delete) (string, error) {
	q := `delete from car where uuid=$1 returning uuid`
	_, err := r.client.Exec(ctx, q, uuid.UUID)
	if err != nil {
		return "", err
	}
	return uuid.UUID, nil
}
