package model

type AuthenticationModel struct {
	Login          string `json:"login"`
	Password       string `json:"password"`
	Token          string `json:"token"`
	IsTokenExpired bool   `json:"is_token_expired"`
}
