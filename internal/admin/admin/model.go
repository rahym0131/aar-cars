package admin

type GetUserData struct {
	UUID     string `json:"uuid"`
	Type     string `json:"type"`
	Username string `json:"username"`
	Password string `json:"password"`
	JobId    int    `json:"job_id"`
}

type ResultTokenDTO struct {
	UUID         string `json:"uuid"`
	Token        string `json:"token"`
	RefreshToken string `json:"refreshToken"`
	Type         string `json:"type"`
}

type AdminLogin struct {
	Username string `json:"username"`
	Password string `json:"password"`
}
