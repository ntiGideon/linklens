package models

import (
	"context"
	"errors"
	"github.com/ntiGideon/ent"
	"github.com/ntiGideon/ent/user"
	"golang.org/x/crypto/bcrypt"
)

type UserModel struct {
	DB *ent.Client
}

func (m *UserModel) Register(ctx context.Context, dto *RegisterDto) error {
	usernameExit, err := m.UsernameExist(ctx, dto.Username)
	if err != nil {
		return err
	}
	if usernameExit {
		return UsernameAlreadyExistsError
	}

	emailExit, err := m.EmailExist(ctx, dto.Email)
	if err != nil {
		return err
	}
	if emailExit {
		return EmailAlreadyExistsError
	}

	hashedPassword, err := m.HashPassword(dto.Password)
	if err != nil {
		return err
	}
	displayName, err := m.DB.Profile.Create().SetDisplayName(dto.Fullname).Save(ctx)
	if err != nil {
		return err
	}

	_, err = m.DB.User.Create().
		SetEmail(dto.Email).
		SetUsername(dto.Username).
		SetEmailVerified(false).
		SetProfile(displayName).
		SetPassword(hashedPassword).Save(ctx)
	if err != nil {
		return err
	}
	return nil
}

func (m *UserModel) GetUserByEmailOrUsername(ctx context.Context, emailOrUsername string) (*ent.User, error) {
	userData, err := m.DB.User.Query().Where(user.Or(user.UsernameEQ(emailOrUsername)), user.EmailEQ(emailOrUsername)).First(ctx)
	if err != nil {
		return nil, err
	}
	return userData, nil
}

func (m *UserModel) UsernameExist(ctx context.Context, username string) (bool, error) {
	usernameExist, err := m.DB.User.Query().Where(user.UsernameEQ(username)).Exist(ctx)
	return usernameExist, err
}

func (m *UserModel) EmailExist(ctx context.Context, email string) (bool, error) {
	emailExist, err := m.DB.User.Query().Where(user.EmailEQ(email)).Exist(ctx)
	return emailExist, err
}

func (m *UserModel) PasswordCheck(ctx context.Context, hashed string, password string) (bool, error) {
	err := bcrypt.CompareHashAndPassword([]byte(hashed), []byte(password))
	if err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return false, InvalidCredentialsError
		} else {
			return false, err
		}
	}
	return true, nil
}

func (m *UserModel) HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}
