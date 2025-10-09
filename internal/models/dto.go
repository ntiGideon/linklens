package models

import (
	"github.com/ntiGideon/ent"
	validator "github.com/ntiGideon/internal/validators"
	"time"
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

type AnalyticsData struct {
	User            *ent.User
	Profile         *ent.Profile
	TotalClicks     int
	ProfileViews    int
	TotalLinks      int
	CTR             float64
	TopLinks        []TopLink
	TopLocations    []LocationData
	DeviceBreakdown []DeviceData
	AllLinks        []LinkAnalytics
	TimeRange       string
	StartDate       time.Time
	EndDate         time.Time
}

type TopLink struct {
	ID         int
	Title      string
	URL        string
	Icon       string
	ClickCount int
	Percentage float64
}

type LocationData struct {
	Country    string
	Clicks     int
	Percentage float64
}

type DeviceData struct {
	Device     string
	Clicks     int
	Percentage float64
	Color      string
}

type LinkAnalytics struct {
	ID             int
	Title          string
	URL            string
	Icon           string
	ClickCount     int
	UniqueVisitors int
	CTR            float64
	Status         string
	TrendPositive  bool
	Change         float64
	CreatedAt      time.Time
}

type DateRange struct {
	StartDate time.Time
	EndDate   time.Time
	Range     string // "7d", "30d", "90d", "1y", "custom"
}

type SettingsData struct {
	User            *ent.User
	Profile         *ent.Profile
	Account         AccountSettings
	ProfileSettings ProfileSettings
	Security        SecuritySettings
	Preferences     PreferenceSettings
	Billing         BillingSettings
	Integrations    []Integration
}

type AccountSettings struct {
	Email              string
	Username           string
	FullName           string
	Language           string
	Timezone           string
	DateFormat         string
	EmailNotifications bool
	MarketingEmails    bool
}

type ProfileSettings struct {
	DisplayName string
	Bio         string
	Location    string
	Website     string
	SocialLinks []SocialLink
}

type SecuritySettings struct {
	TwoFactorEnabled bool
	LastLogin        time.Time
	ActiveSessions   int
	PasswordAge      int // days since last password change
}

type PreferenceSettings struct {
	Theme          string
	CompactView    bool
	AutoSave       bool
	ResultsPerPage int
}

type BillingSettings struct {
	Plan            string
	Status          string
	NextBillingDate *time.Time
	StorageUsed     int64
	StorageLimit    int64
}

type Integration struct {
	Name       string
	Icon       string
	Connected  bool
	LastSynced *time.Time
}

type SocialLink struct {
	Platform string
	URL      string
	Icon     string
}

type UpdateSettingsRequest struct {
	Section  string                 `json:"section"`
	Settings map[string]interface{} `json:"settings"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
	ConfirmPassword string `json:"confirmPassword"`
}
