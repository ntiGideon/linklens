package models

import (
	"context"
	"errors"
	"fmt"
	"github.com/ntiGideon/ent"
	"github.com/ntiGideon/ent/user"
	"golang.org/x/crypto/bcrypt"
	"strings"
	"time"
)

type UserModel struct {
	DB *ent.Client
}

// Register handles both traditional and OAuth registration
func (m *UserModel) Register(ctx context.Context, dto *RegisterDto) error {
	// Check if user already exists with email or username
	exists, err := m.DB.User.
		Query().
		Where(user.Or(user.Email(dto.Email), user.Username(dto.Username))).
		Exist(ctx)
	if err != nil {
		return err
	}
	if exists {
		return EmailAlreadyExistsError // or UsernameAlreadyExistsError
	}

	// Hash password only if provided (not for OAuth users)
	var hashedPassword string
	if dto.Password != "" {
		hashedPassword, err = m.HashPassword(dto.Password)
		if err != nil {
			return err
		}
	}

	// Determine user state
	userState := user.StatePENDING
	if dto.Provider != "local" {
		userState = user.StateVERIFIED // OAuth users are automatically verified
	}

	createProfile, _ := m.DB.Profile.Create().SetDisplayName(dto.Fullname).SetProfilePicture(dto.AvatarURL).Save(ctx)

	// Create user
	_, err = m.DB.User.
		Create().
		SetEmail(dto.Email).
		SetUsername(dto.Username).
		SetPassword(hashedPassword).
		SetProvider(dto.Provider).
		SetProviderID(dto.ProviderID).
		SetEmailVerified(dto.EmailVerified).
		SetState(userState).
		SetProfile(createProfile).
		Save(ctx)
	if err != nil {
		return err
	}

	return err
}

// RegisterOAuth handles OAuth user registration
func (m *UserModel) RegisterOAuth(ctx context.Context, dto *RegisterDto) (*ent.User, error) {
	// Generate username from email if not provided
	if dto.Username == "" {
		dto.Username = m.generateUsernameFromEmail(dto.Email)
	}

	// Ensure username is unique
	uniqueUsername := dto.Username
	counter := 1
	for {
		exists, err := m.UsernameExist(ctx, uniqueUsername)
		if err != nil {
			return nil, err
		}
		if !exists {
			break
		}
		uniqueUsername = fmt.Sprintf("%s%d", dto.Username, counter)
		counter++
	}
	dto.Username = uniqueUsername

	// Create user
	userRecord, err := m.DB.User.
		Create().
		SetEmail(dto.Email).
		SetUsername(dto.Username).
		SetProvider(dto.Provider).
		SetProviderID(dto.ProviderID).
		SetEmailVerified(true).
		SetState(user.StateVERIFIED).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	// Create profile
	_, err = m.DB.Profile.
		Create().
		SetUser(userRecord).
		SetDisplayName(dto.Fullname).
		SetProfilePicture(dto.AvatarURL).
		Save(ctx)
	if err != nil {
		// If profile creation fails, delete the user
		m.DB.User.DeleteOne(userRecord).Exec(ctx)
		return nil, err
	}

	return userRecord, nil
}

// GetUserByProvider finds a user by their OAuth provider and provider ID
func (m *UserModel) GetUserByProvider(ctx context.Context, provider, providerID string) (*ent.User, error) {
	userData, err := m.DB.User.
		Query().
		Where(user.Provider(provider), user.ProviderID(providerID)).
		First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	return userData, nil
}

// LinkProvider links an OAuth provider to an existing user
func (m *UserModel) LinkProvider(ctx context.Context, userID int, provider, providerID, providerUsername string) error {
	_, err := m.DB.User.
		UpdateOneID(userID).
		SetProvider(provider).
		SetProviderID(providerID).
		//SetProviderUsername(providerUsername).
		Save(ctx)
	return err
}

// UpdateLastLogin updates the user's last login time
func (m *UserModel) UpdateLastLogin(ctx context.Context, userID int) error {
	_, err := m.DB.User.
		UpdateOneID(userID).
		SetLastLogin(time.Now()).
		Save(ctx)
	return err
}

// FindOrCreateGoogleUser finds an existing user or creates a new one for Google OAuth
func (m *UserModel) FindOrCreateGoogleUser(ctx context.Context, userInfo *GoogleUserInfo) (*ent.User, error) {
	// First, try to find user by Google ID
	existingUser, err := m.GetUserByProvider(ctx, "google", userInfo.ID)
	if err != nil {
		return nil, err
	}
	if existingUser != nil {
		// Update last login
		err = m.UpdateLastLogin(ctx, existingUser.ID)
		return existingUser, err
	}

	// Then, try to find user by email
	existingUser, err = m.GetUserByEmail(ctx, userInfo.Email)
	if err != nil {
		return nil, err
	}
	if existingUser != nil {
		// Link Google account to existing user
		err = m.LinkProvider(ctx, existingUser.ID, "google", userInfo.ID, userInfo.Email)
		if err != nil {
			return nil, err
		}
		// Update last login
		err = m.UpdateLastLogin(ctx, existingUser.ID)
		return existingUser, err
	}

	// Create new user
	registerDto := &RegisterDto{
		Email:            userInfo.Email,
		Username:         m.generateUsernameFromEmail(userInfo.Email),
		Fullname:         userInfo.Name,
		Provider:         "google",
		ProviderID:       userInfo.ID,
		ProviderUsername: userInfo.Email,
		AvatarURL:        userInfo.Picture,
		EmailVerified:    userInfo.VerifiedEmail,
	}

	return m.RegisterOAuth(ctx, registerDto)
}

// GetUserByEmail finds a user by email
func (m *UserModel) GetUserByEmail(ctx context.Context, email string) (*ent.User, error) {
	userData, err := m.DB.User.
		Query().
		Where(user.Email(email)).
		First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	return userData, nil
}

// Existing methods with minor adjustments...

func (m *UserModel) Login(ctx context.Context, dto *LoginDto) (*ent.User, error) {
	userData, err := m.DB.User.Query().Where(
		user.And(user.Or(user.Username(dto.EmailUsername), user.Email(dto.EmailUsername)))).First(ctx)

	if err != nil {
		return nil, EmailUsernameInvalidError
	}
	if userData == nil {
		return nil, EmailUsernameInvalidError
	}

	// For OAuth users without password, check if they're trying password login
	if userData.Provider != "local" && dto.Password != "" {
		return nil, InvalidCredentialsError
	}

	// For local users, verify password
	if userData.Provider == "local" {
		if userData.State == user.StateFRESH || userData.State == user.StatePENDING {
			return nil, AccountNotVerifiedError
		}

		passwordCorrect, err := m.PasswordCheck(userData.Password, dto.Password)
		if err != nil {
			if errors.Is(err, InvalidCredentialsError) {
				return nil, InvalidCredentialsError
			} else {
				return nil, err
			}
		}
		if !passwordCorrect {
			return nil, InvalidCredentialsError
		}
	}

	// Update last login
	err = m.UpdateLastLogin(ctx, userData.ID)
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

func (m *UserModel) PasswordCheck(hashed string, password string) (bool, error) {
	if hashed == "" {
		return false, InvalidCredentialsError
	}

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

// generateUsernameFromEmail creates a username from email address
func (m *UserModel) generateUsernameFromEmail(email string) string {
	// Remove everything after @
	username := strings.Split(email, "@")[0]
	// Remove special characters
	username = strings.ToLower(username)
	username = strings.ReplaceAll(username, ".", "_")
	username = strings.ReplaceAll(username, "-", "_")
	// Remove any non-alphanumeric characters except underscore
	var result strings.Builder
	for _, char := range username {
		if (char >= 'a' && char <= 'z') || (char >= '0' && char <= '9') || char == '_' {
			result.WriteRune(char)
		}
	}
	return result.String()
}

// GoogleUserInfo represents Google OAuth user information
type GoogleUserInfo struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	VerifiedEmail bool   `json:"verified_email"`
	Name          string `json:"name"`
	GivenName     string `json:"given_name"`
	FamilyName    string `json:"family_name"`
	Picture       string `json:"picture"`
	Locale        string `json:"locale"`
}

func (m *UserModel) UserExistById(ctx context.Context, id int) (bool, error) {
	userExists, _ := m.DB.User.Query().Where(user.IDEQ(id)).Exist(ctx)
	if userExists {
		return true, nil
	}
	return false, nil
}

func (m *UserModel) GetUserById(ctx context.Context, id int) (*ent.User, error) {
	userData, err := m.DB.User.Query().Where(user.ID(id)).WithProfile().First(ctx)
	if err != nil {
		return nil, err
	}
	return userData, nil
}
