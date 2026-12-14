package auth

type LoginResponse struct {
	Success bool
	Msg     string
	Data    LoginData
}

type LoginData struct {
	AccessToken string
	Username    string
}
