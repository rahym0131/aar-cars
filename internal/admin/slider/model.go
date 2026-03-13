package slider

type AddSlider struct {
	UUID  string `json:"uuid"`
	Image string `json:"image"`
}

type GetSlider struct {
	UUID  string `json:"uuid"`
	Image string `json:"image"`
}

type Delete struct {
	UUID string `json:"uuid"`
}
