package class

type AddClass struct {
	UUID    string `json:"uuid"`
	Name    string `json:"name"`
	ModelId string `json:"model_id"`
}

type GetClass struct {
	UUID      string `json:"uuid"`
	Name      string `json:"name"`
	ModelId   string `json:"model_id"`
	ModelName string `json:"model_name"`
}

type Delete struct {
	UUID string `json:"uuid"`
}
