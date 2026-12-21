package auth

import "errors"

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidToken       = errors.New("invalid token")
	ErrTokenRevoked       = errors.New("token revoked")
	ErrInvalidApiKey      = errors.New("invalid api key")
	ErrNoApiKey           = errors.New("you don't have an api key")
	ErrWrongPassword      = errors.New("password is incorrect")
)
