package models

import (
	"context"
	"time"

	"github.com/ntiGideon/ent"
	"github.com/ntiGideon/ent/profile"
	"github.com/ntiGideon/ent/user"
	"golang.org/x/crypto/bcrypt"
)

type SettingsModel struct {
	DB *ent.Client
}

func (m *SettingsModel) GetSettingsData(ctx context.Context, userId int) (*SettingsData, error) {
	userData, err := m.DB.User.
		Query().
		Where(user.ID(userId)).
		WithProfile().
		First(ctx)
	if err != nil {
		return nil, err
	}

	// Get account settings
	accountSettings := m.getAccountSettings(userData)

	// Get profile settings
	profileSettings := m.getProfileSettings(userData.Edges.Profile)

	// Get security settings
	securitySettings := m.getSecuritySettings(userData)

	// Get preference settings
	preferenceSettings := m.getPreferenceSettings(userData)

	// Get billing settings
	billingSettings := m.getBillingSettings(userData)

	// Get integrations
	integrations := m.getIntegrations(userData)

	data := &SettingsData{
		User:            userData,
		Profile:         userData.Edges.Profile,
		Account:         accountSettings,
		ProfileSettings: profileSettings,
		Security:        securitySettings,
		Preferences:     preferenceSettings,
		Billing:         billingSettings,
		Integrations:    integrations,
	}

	return data, nil
}

func (m *SettingsModel) getAccountSettings(userData *ent.User) AccountSettings {
	return AccountSettings{
		Email:              userData.Email,
		Username:           userData.Username,
		FullName:           userData.Edges.Profile.DisplayName,
		Language:           "English", // Default
		Timezone:           "UTC",     // Default
		DateFormat:         "MM/DD/YYYY",
		EmailNotifications: true,
		MarketingEmails:    false,
	}
}

func (m *SettingsModel) getProfileSettings(profileData *ent.Profile) ProfileSettings {
	return ProfileSettings{
		DisplayName: profileData.DisplayName,
		Bio:         profileData.Bio,
		Location:    profileData.Location,
		Website:     profileData.Website,
		SocialLinks: []SocialLink{
			{Platform: "Twitter", URL: "", Icon: "fab fa-twitter"},
			{Platform: "Instagram", URL: "", Icon: "fab fa-instagram"},
			{Platform: "GitHub", URL: "", Icon: "fab fa-github"},
			{Platform: "LinkedIn", URL: "", Icon: "fab fa-linkedin"},
		},
	}
}

func (m *SettingsModel) getSecuritySettings(userData *ent.User) SecuritySettings {
	passwordAge := 0
	if userData.UpdatedAt.After(userData.CreatedAt) {
		passwordAge = int(time.Since(userData.UpdatedAt).Hours() / 24)
	}

	return SecuritySettings{
		TwoFactorEnabled: false,
		LastLogin:        userData.LastLogin,
		ActiveSessions:   1, // Simplified
		PasswordAge:      passwordAge,
	}
}

func (m *SettingsModel) getPreferenceSettings(userData *ent.User) PreferenceSettings {
	return PreferenceSettings{
		Theme:          "dark",
		CompactView:    false,
		AutoSave:       true,
		ResultsPerPage: 25,
	}
}

func (m *SettingsModel) getBillingSettings(userData *ent.User) BillingSettings {
	nextBilling := time.Now().AddDate(0, 1, 0) // Default to next month
	return BillingSettings{
		Plan:            "Free",
		Status:          "active",
		NextBillingDate: &nextBilling,
		StorageUsed:     125 * 1024 * 1024,      // 125 MB
		StorageLimit:    1 * 1024 * 1024 * 1024, // 1 GB
	}
}

func (m *SettingsModel) getIntegrations(userData *ent.User) []Integration {
	return []Integration{
		{
			Name:       "Google",
			Icon:       "fab fa-google",
			Connected:  userData.Provider == "google",
			LastSynced: &userData.LastLogin,
		},
		{
			Name:       "GitHub",
			Icon:       "fab fa-github",
			Connected:  false,
			LastSynced: nil,
		},
		{
			Name:       "Slack",
			Icon:       "fab fa-slack",
			Connected:  false,
			LastSynced: nil,
		},
	}
}

func (m *SettingsModel) UpdateAccountSettings(ctx context.Context, userId int, settings AccountSettings) error {
	_, err := m.DB.User.
		UpdateOneID(userId).
		SetUsername(settings.Username).
		Save(ctx)
	if err != nil {
		return err
	}

	_, err = m.DB.Profile.
		Update().
		Where(profile.HasUserWith(user.ID(userId))).
		SetDisplayName(settings.FullName).
		Save(ctx)

	return err
}

func (m *SettingsModel) UpdateProfileSettings(ctx context.Context, userId int, settings ProfileSettings) error {
	_, err := m.DB.Profile.
		Update().
		Where(profile.HasUserWith(user.ID(userId))).
		SetDisplayName(settings.DisplayName).
		SetBio(settings.Bio).
		SetLocation(settings.Location).
		SetWebsite(settings.Website).
		Save(ctx)
	return err
}

func (m *SettingsModel) ChangePassword(ctx context.Context, userId int, currentPassword, newPassword string) error {
	userData, err := m.DB.User.
		Query().
		Where(user.ID(userId)).
		First(ctx)
	if err != nil {
		return err
	}

	// Verify current password
	if userData.Password != "" {
		err = bcrypt.CompareHashAndPassword([]byte(userData.Password), []byte(currentPassword))
		if err != nil {
			return InvalidCredentialsError
		}
	}

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	// Update password
	_, err = m.DB.User.
		UpdateOneID(userId).
		SetPassword(string(hashedPassword)).
		Save(ctx)
	return err
}

func (m *SettingsModel) DeleteAccount(ctx context.Context, userId int) error {
	// Soft delete - update user state
	_, err := m.DB.User.
		UpdateOneID(userId).
		SetState(user.StateDELETED).
		Save(ctx)
	return err
}
