package brand

type AddBrand struct {
	UUID string `json:"uuid"`
	Name string `json:"name"`
}

type GetBrand struct {
	UUID string `json:"uuid"`
	Name string `json:"name"`
}

type Delete struct {
	UUID string `json:"uuid"`
}
