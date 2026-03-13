package db

import (
	"cars/internal/client/user"
	"cars/pkg/client/postgresql"
	"cars/pkg/logging"
	"context"
	"fmt"
)

type repository struct {
	client postgresql.Client
	logger *logging.Logger
}

func NewRepository(client postgresql.Client, logger *logging.Logger) user.Repository {
	return &repository{
		client: client,
		logger: logger,
	}
}

func (r repository) GetCar(ctx context.Context) ([]user.GetCar, error) {
	var list []user.GetCar

	q := `SELECT 
    c.uuid, 
    c.brand_id,
    b.name AS brand_name,
    c.model_id,
    m.name AS model_name,
    c.price,
    c.year,
    c.main_photo,
    c.created_at
FROM car c
left join
brand b on c.brand_id = b.uuid
    left join
    model m on c.model_id = m.uuid
                  ORDER BY c.created_at DESC 

`

	rows, err := r.client.Query(ctx, q)
	if err != nil {
		return list, err
	}
	defer rows.Close()

	for rows.Next() {
		var result user.GetCar
		err = rows.Scan(&result.UUID, &result.BrandId, &result.BrandName, &result.ModelId,
			&result.ModelName, &result.Price, &result.Year, &result.MainPhoto, &result.CreatedAt)
		if err != nil {
			fmt.Println("Get rows scan => ", err)
		}
		list = append(list, result)
	}

	return list, err
}

func (r repository) GetSlider(ctx context.Context) ([]user.GetSlider, error) {
	var list []user.GetSlider

	q := `SELECT uuid, image
			FROM slider   
			ORDER BY created_at DESC 
`

	rows, err := r.client.Query(ctx, q)
	if err != nil {
		return list, err
	}
	defer rows.Close()

	for rows.Next() {
		var result user.GetSlider
		err = rows.Scan(&result.UUID, &result.Image)
		if err != nil {
			fmt.Println("Get rows scan => ", err)
		}
		list = append(list, result)
	}

	return list, err
}

func (r repository) GetCarID(ctx context.Context, list user.GetCarID) (user.GetCarID, error) {
	selectQuery := `SELECT viewed FROM car WHERE uuid = $1`
	updateQuery := `UPDATE car SET viewed = $1 WHERE uuid = $2 RETURNING uuid`
	q := `SELECT 
    c.uuid,
    c.brand_id, 
       b.name, 
    c.model_id, 
       m.name, 
       year, 
       class_id, 
       cl.name,
       motor,
       odometer,
       drive_id,
       d.name,
    vin_code,
       price,
       location_id,
       l.name,
    phone_number,
    change,
    credit,
    main_photo,
    damaged_photos,
    photos,
    description,
       viewed, 
       c.created_at 
FROM car c
left join model m on c.model_id = m.uuid
    left join brand b on c.brand_id = b.uuid
    left join class cl on c.class_id = cl.uuid  
    left join location l on c.location_id = l.uuid
    left join drive d on c.drive_id = d.uuid  
      where c.uuid = $1
			ORDER BY c.created_at DESC`

	err := r.client.QueryRow(ctx, selectQuery, list.UUID).Scan(&list.Viewed)
	if err != nil {
		return user.GetCarID{}, err
	}
	list.Viewed++

	var uuid string
	err = r.client.QueryRow(ctx, updateQuery, list.Viewed, list.UUID).Scan(&uuid)
	if err != nil {
		return user.GetCarID{}, err
	}

	err = r.client.QueryRow(ctx, q, list.UUID).Scan(
		&list.UUID, &list.BrandId, &list.BrandName,
		&list.ModelId, &list.ModelName, &list.Year, &list.ClassId,
		&list.ClassName, &list.Motor, &list.Odometer, &list.DriveId,
		&list.DriveName, &list.VinCode, &list.Price, &list.LocationId,
		&list.LocationName, &list.PhoneNumber, &list.Change, &list.Credit, &list.MainPhoto,
		&list.DamagePhotos, &list.Photos, &list.Description, &list.Viewed, &list.CreatedAt)

	if err != nil {
		return user.GetCarID{}, err
	}

	return list, nil
}

func (r *repository) GetCarCounter(ctx context.Context) (user.GetCarCounter, error) {
	var list user.GetCarCounter

	q := `SELECT COUNT(*) FROM car`

	err := r.client.QueryRow(ctx, q).Scan(&list.Count)
	if err != nil {
		fmt.Println("error", err)
	}

	return list, nil
}
