package location

type AddLocation struct {
	UUID string `json:"uuid"`
	Name string `json:"name"`
}

type GetLocation struct {
	UUID string `json:"uuid"`
	Name string `json:"name"`
}

type Delete struct {
	UUID string `json:"uuid"`
}
