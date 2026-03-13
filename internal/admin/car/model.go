package car

type AddCar struct {
	UUID          string   `json:"uuid"`
	BrandId       string   `json:"brand_id"`
	ModelId       string   `json:"model_id"`
	ClassId       string   `json:"class_id"`
	Year          string   `json:"year"`
	Motor         string   `json:"motor"`
	Odometer      string   `json:"odometer"`
	DriveId       string   `json:"drive_id"`
	VinCode       string   `json:"vin_code"`
	Price         string   `json:"price"`
	LocationId    string   `json:"location_id"`
	PhoneNumber   string   `json:"phone_number"`
	Change        bool     `json:"change"`
	Credit        bool     `json:"credit"`
	MainPhoto     string   `json:"main_photo"`
	Photos        []string `json:"photos"`
	DamagedPhotos []string `json:"damaged_photos"`
	Description   string   `json:"description"`
}

type GetCar struct {
	UUID         string `json:"uuid"`
	BrandId      string `json:"brand_id"`
	BrandName    string `json:"brand_name"`
	ModelId      string `json:"model_id"`
	ModelName    string `json:"model_name"`
	Year         string `json:"year"`
	Price        string `json:"price"`
	LocationId   string `json:"location_id"`
	LocationName string `json:"location_name"`
	MainPhoto    string `json:"main_photo"`
}

type Delete struct {
	UUID string `json:"uuid"`
}
