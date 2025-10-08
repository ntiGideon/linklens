package models

import (
	"github.com/ntiGideon/ent"
	validator "github.com/ntiGideon/internal/validators"
)

type RegisterDto struct {
	Fullname         string `json:"fullname"`
	Username         string `form:"username"`
	Password         string `form:"password"`
	Email            string `form:"email"`
	Provider         string `form:"-"` // "local", "google", etc.
	ProviderID       string `form:"-"` // Provider's user ID
	ProviderUsername string `form:"-"` // Provider's username
	AvatarURL        string `form:"-"` // Profile picture URL
	EmailVerified    bool   `form:"-"` // Whether email is verified

	validator.Validator `form:"-"`
}

type LoginDto struct {
	EmailUsername string `form:"email_username"`
	Password      string `form:"password"`
	RememberMe    bool   `form:"remember_me"`

	validator.Validator `form:"-"`
}

// DashboardData represents the data needed for the dashboard
type DashboardData struct {
	User         *ent.User
	Profile      *ent.Profile
	Links        []*ent.Link
	TotalClicks  int
	TotalLinks   int
	ActiveLinks  int
	RecentClicks []*ent.Click
}

type CreateLinkDto struct {
	Title       string `form:"title"`
	URL         string `form:"url"`
	Description string `form:"description"`
	Icon        string `form:"icon"`

	validator.Validator `form:"-"`
}

type ReorderData struct {
	LinkIDs []int `json:"linkIds"`
}

type CustomizeData struct {
	User            *ent.User
	Profile         *ent.Profile
	Themes          []*ent.Theme
	SelectedTheme   string
	CustomTheme     *CustomTheme
	SocialPlatforms []SocialPlatform
	UserIsPremium   bool
}

type CustomTheme struct {
	BackgroundColor string
	TextColor       string
	ButtonColor     string
	ButtonTextColor string
}

type SocialPlatform struct {
	Name        string
	Icon        string
	URL         string
	Placeholder string
}
