package drive

type AddDrive struct {
	UUID string `json:"uuid"`
	Name string `json:"name"`
}

type GetDrive struct {
	UUID string `json:"uuid"`
	Name string `json:"name"`
}

type Delete struct {
	UUID string `json:"uuid"`
}
