package user

import "time"

type GetCar struct {
	UUID      string     `json:"uuid"`
	BrandId   string     `json:"brand_id"`
	BrandName string     `json:"brand_name"`
	ModelId   string     `json:"model_id"`
	ModelName string     `json:"model_name"`
	Price     string     `json:"price"`
	Year      string     `json:"year"`
	MainPhoto string     `json:"main_photo"`
	CreatedAt *time.Time `json:"created_at"`
}

type GetCarID struct {
	UUID         string     `json:"uuid"`
	BrandId      string     `json:"brand_id"`
	BrandName    string     `json:"brand_name"`
	ModelId      string     `json:"model_id"`
	ModelName    string     `json:"model_name"`
	Year         string     `json:"year"`
	ClassId      string     `json:"class_id"`
	ClassName    string     `json:"class_name"`
	Motor        string     `json:"motor"`
	Odometer     string     `json:"odometer"`
	DriveId      string     `json:"drive_id"`
	DriveName    string     `json:"drive_name"`
	VinCode      string     `json:"vin_code"`
	Price        string     `json:"price"`
	LocationId   string     `json:"location_id"`
	LocationName string     `json:"location_name"`
	PhoneNumber  string     `json:"phone_number"`
	Change       bool       `json:"change"`
	Credit       bool       `json:"credit"`
	MainPhoto    string     `json:"main_photo"`
	DamagePhotos []string   `json:"damage_photos"`
	Photos       []string   `json:"photos"`
	Description  string     `json:"description"`
	Viewed       int        `json:"viewed"`
	CreatedAt    *time.Time `json:"created_at"`
}

type GetCarCounter struct {
	Count int `json:"count"`
}

type GetSlider struct {
	UUID  string `json:"uuid"`
	Image string `json:"image"`
}
