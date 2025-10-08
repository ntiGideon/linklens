package models

import (
	"context"
	"github.com/ntiGideon/ent"
	"github.com/ntiGideon/ent/theme"
	"github.com/ntiGideon/ent/user"
)

type CustomizeModel struct {
	DB *ent.Client
}

func (m *CustomizeModel) Customize(ctx context.Context, userId int) (*CustomizeData, error) {
	userData, err := m.DB.User.
		Query().
		Where(user.ID(userId)).
		WithProfile().
		First(ctx)
	if err != nil {
		return nil, err
	}

	// Get all available themes
	themes, err := m.DB.Theme.
		Query().
		Order(ent.Asc(theme.FieldIsDefault), ent.Asc(theme.FieldName)).
		All(ctx)
	if err != nil {
		return nil, err
	}

	// Get user's custom theme or create default
	customTheme := m.getUserCustomTheme(ctx, userData)

	// Prepare social platforms data
	socialPlatforms := []SocialPlatform{
		{Name: "Twitter", Icon: "fab fa-twitter", Placeholder: "https://twitter.com/username"},
		{Name: "Instagram", Icon: "fab fa-instagram", Placeholder: "https://instagram.com/username"},
		{Name: "YouTube", Icon: "fab fa-youtube", Placeholder: "https://youtube.com/username"},
		{Name: "GitHub", Icon: "fab fa-github", Placeholder: "https://github.com/username"},
		{Name: "LinkedIn", Icon: "fab fa-linkedin", Placeholder: "https://linkedin.com/in/username"},
		{Name: "Facebook", Icon: "fab fa-facebook", Placeholder: "https://facebook.com/username"},
	}

	// Check if user has premium features
	isPremium := m.checkUserPremiumStatus(userData)

	data := CustomizeData{
		User:            userData,
		Profile:         userData.Edges.Profile,
		Themes:          themes,
		SelectedTheme:   userData.Edges.Profile.Theme,
		CustomTheme:     customTheme,
		SocialPlatforms: socialPlatforms,
		UserIsPremium:   isPremium,
	}

	return &data, nil
}

func (m *CustomizeModel) getUserCustomTheme(ctx context.Context, userData *ent.User) *CustomTheme {
	// In a real implementation, you'd fetch this from the database
	// For now, return default theme matching your color scheme
	return &CustomTheme{
		BackgroundColor: "#F0EAD6",
		TextColor:       "#701C1C",
		ButtonColor:     "#701C1C",
		ButtonTextColor: "#FFFFFF",
	}
}

func (m *CustomizeModel) checkUserPremiumStatus(userData *ent.User) bool {
	// Check user's subscription status
	// For now, return false as placeholder
	return false
}
