package models

import "errors"

var (
	UsernameAlreadyExistsError = errors.New("models: username already exists")
	EmailAlreadyExistsError    = errors.New("models: email already exists")
	InvalidCredentialsError    = errors.New("models: invalid credentials")
	EmailUsernameInvalidError  = errors.New("models: email or username is invalid")
	AccountNotVerifiedError    = errors.New("models: account is not verified")
	ErrLinkAlreadyExists       = errors.New("models: link with this URL already exists")
	LinkIDNotFoundError        = errors.New("models: link with this ID does not exist")
	FailedToUpdateLinkError    = errors.New("models: failed to update link")

	ErrorParsingForms = "could not parse form: "
)
