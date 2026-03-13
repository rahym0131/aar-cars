package model

type AddModel struct {
	UUID    string `json:"uuid"`
	Name    string `json:"name"`
	BrandId string `json:"brand_id"`
}

type GetModel struct {
	UUID      string `json:"uuid"`
	Name      string `json:"name"`
	BrandId   string `json:"brand_id"`
	BrandName string `json:"brand_name"`
}

type Delete struct {
	UUID string `json:"uuid"`
}
