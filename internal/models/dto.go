package models

import validator "github.com/ntiGideon/internal/validators"

type RegisterDto struct {
	Fullname string `json:"fullname"`
	Username string `form:"username"`
	Password string `form:"password"`
	Email    string `form:"email"`

	validator.Validator `form:"-"`
}
