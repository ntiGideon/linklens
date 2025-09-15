package models

import "errors"

var (
	UsernameAlreadyExistsError = errors.New("models: username already exists")
	EmailAlreadyExistsError    = errors.New("models: email already exists")
	InvalidCredentialsError    = errors.New("models: invalid credentials")
)
