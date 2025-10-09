package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/ntiGideon/ent"
	"github.com/ntiGideon/internal/auth"
	"github.com/ntiGideon/internal/models"
	validator "github.com/ntiGideon/internal/validators"
	"golang.org/x/crypto/bcrypt"
	"net/http"
	"strconv"
	"time"
)

func (app *application) getToast(r *http.Request) map[string]interface{} {
	val := app.sessionManager.Pop(r.Context(), "toast")
	if val == nil {
		return nil
	}

	toast, ok := val.(map[string]interface{})
	if !ok {
		app.logger.Error(models.InvalidToast)
		return nil
	}

	if toast["Message"] == nil {
		return nil
	}

	return toast
}

func (app *application) putToast(r *http.Request, responseType string, message string) {
	toastDto := map[string]interface{}{
		"Type":    responseType,
		"Message": message,
	}
	app.sessionManager.Put(r.Context(), "toast", toastDto)
}

func (app *application) homepage(w http.ResponseWriter, r *http.Request) {
	pageData := app.newTemplate(r)

	pageData.Toast = app.getToast(r)
	app.render(w, r, http.StatusOK, "homepage.gohtml", pageData)
}

func (app *application) registerPage(w http.ResponseWriter, r *http.Request) {

	pageData := app.newTemplate(r)
	pageData.Form = models.RegisterDto{}
	pageData.Toast = app.getToast(r)
	app.render(w, r, http.StatusOK, "register.gohtml", pageData)
}

// Add this to your existing handler file
func (app *application) analyticsPage(w http.ResponseWriter, r *http.Request) {
	pageData := app.newTemplate(r)

	userId := app.sessionManager.GetInt(r.Context(), "authenticatedUserID")
	if userId == 0 {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Parse date range from query parameters
	dateRange := parseDateRangeFromRequest(r)

	// Get analytics data
	analyticsData, err := app.analyticsClient.GetAnalyticsData(r.Context(), userId, dateRange)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	// Get user data for the template
	userData, err := app.userClient.GetUserById(r.Context(), userId)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	// Calculate top link clicks for stats
	//topLinkClicks := 0
	//if len(analyticsData.TopLinks) > 0 {
	//	topLinkClicks = analyticsData.TopLinks[0].ClickCount
	//}

	// Add additional calculated fields
	analyticsData.User = userData
	analyticsData.Profile = userData.Edges.Profile

	pageData.AnalyticsData = *analyticsData
	pageData.Toast = app.getToast(r)

	app.render(w, r, http.StatusOK, "analytics.gohtml", pageData)
}

// Helper function to parse date range from request
func parseDateRangeFromRequest(r *http.Request) models.DateRange {
	rangeParam := r.URL.Query().Get("range")
	if rangeParam == "" {
		rangeParam = "30d" // Default to 30 days
	}

	dateRange := models.DateRange{
		Range: rangeParam,
	}

	// Handle custom date range
	if rangeParam == "custom" {
		startDateStr := r.URL.Query().Get("start_date")
		endDateStr := r.URL.Query().Get("end_date")

		if startDateStr != "" {
			if startDate, err := time.Parse("2006-01-02", startDateStr); err == nil {
				dateRange.StartDate = startDate
			}
		}
		if endDateStr != "" {
			if endDate, err := time.Parse("2006-01-02", endDateStr); err == nil {
				dateRange.EndDate = endDate
			}
		}
	}

	return dateRange
}

// Add this method to handle analytics data export
func (app *application) exportAnalytics(w http.ResponseWriter, r *http.Request) {
	userId := app.sessionManager.GetInt(r.Context(), "authenticatedUserID")
	if userId == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	format := r.URL.Query().Get("format")
	if format == "" {
		format = "json"
	}

	dateRange := parseDateRangeFromRequest(r)
	analyticsData, err := app.analyticsClient.GetAnalyticsData(r.Context(), userId, dateRange)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	switch format {
	case "csv":
		app.exportAnalyticsCSV(w, analyticsData)
	case "json":
		app.exportAnalyticsJSON(w, r, analyticsData)
	default:
		http.Error(w, "Unsupported format", http.StatusBadRequest)
	}
}

func (app *application) exportAnalyticsJSON(w http.ResponseWriter, r *http.Request, data *models.AnalyticsData) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", "attachment; filename=analytics.json")

	if err := json.NewEncoder(w).Encode(data); err != nil {
		app.serverError(w, r, err)
	}
}

func (app *application) exportAnalyticsCSV(w http.ResponseWriter, data *models.AnalyticsData) {
	// Implement CSV export logic here
	// This would convert the analytics data to CSV format
	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", "attachment; filename=analytics.csv")

	// Basic CSV implementation
	fmt.Fprintf(w, "Metric,Value\n")
	fmt.Fprintf(w, "Total Clicks,%d\n", data.TotalClicks)
	fmt.Fprintf(w, "Profile Views,%d\n", data.ProfileViews)
	fmt.Fprintf(w, "Total Links,%d\n", data.TotalLinks)
	fmt.Fprintf(w, "CTR,%.2f%%\n", data.CTR)
	// Add more metrics as needed
}

func (app *application) linkPage(w http.ResponseWriter, r *http.Request) {
	pageData := app.newTemplate(r)
	customizeData, err := app.customizeClient.Customize(r.Context(), app.sessionManager.GetInt(r.Context(), "authenticatedUserID"))
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	userId := app.sessionManager.GetInt(r.Context(), "authenticatedUserID")

	userData, err := app.userClient.GetUserById(r.Context(), userId)
	if err != nil {
		app.serverError(w, r, err)
		return
	}
	links, err := app.linkClient.GetLinksByUser(r.Context(), userId)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	// Calculate total clicks
	totalClicks := 0
	for _, l := range links {
		totalClicks += l.ClickCount
	}

	// Count active links
	activeLinks := 0
	for _, l := range links {
		if l.Status == "active" {
			activeLinks++
		}
	}

	recentClicks, err := app.linkClient.GetRecentClicksByUser(r.Context(), userId)
	if err != nil {
		recentClicks = []*ent.Click{}
	}

	dashboardData := models.DashboardData{
		User:         userData,
		Profile:      userData.Edges.Profile,
		Links:        links,
		TotalClicks:  totalClicks,
		TotalLinks:   len(links),
		ActiveLinks:  activeLinks,
		RecentClicks: recentClicks,
	}

	pageData.Customize = *customizeData
	pageData.DashboardData = dashboardData
	pageData.Toast = app.getToast(r)
	app.render(w, r, http.StatusOK, "links.gohtml", pageData)
}

func (app *application) createLink(w http.ResponseWriter, r *http.Request) {
	var form models.CreateLinkDto

	err := app.decodePostForm(r, &form)
	if err != nil {
		app.logger.Error("an error occurred while decoding")
		app.clientError(w, http.StatusBadRequest)
		return
	}

	err = r.ParseForm()
	if err != nil {
		app.logger.Error(models.ErrorParsingForms, "error", err.Error())
		app.clientError(w, http.StatusBadRequest)
		return
	}

	dto := models.CreateLinkDto{
		Title:       r.PostForm.Get("title"),
		URL:         r.PostForm.Get("url"),
		Description: r.PostForm.Get("description"),
		Icon:        r.PostForm.Get("icon"),
	}
	dto.CheckField(validator.NotBlank(dto.Title), "title", models.CannotBeBlankField)
	dto.CheckField(validator.NotBlank(dto.URL), "url", models.CannotBeBlankField)
	dto.CheckField(validator.NotBlank(dto.Description), "description", models.CannotBeBlankField)

	if !dto.Valid() {
		app.clientError(w, http.StatusBadRequest)
		data := app.newTemplateData(r)
		data.Form = dto
		app.render(w, r, http.StatusOK, "dashboard.gohtml", data)
		return
	}
	userId := app.sessionManager.GetInt(r.Context(), "authenticatedUserID")

	createdLink, err := app.linkClient.CreateLink(r.Context(), &dto, userId)
	if err != nil {
		if errors.Is(err, models.ErrLinkAlreadyExists) {
			data := app.newTemplateData(r)
			data.Form = dto
			toastDto := map[string]interface{}{
				"Type":    "error",
				"Message": "link with this URL already exists",
			}
			app.sessionManager.Put(r.Context(), "toast", toastDto)
			app.render(w, r, http.StatusBadRequest, "dashboard.gohtml", data)
		} else {
			app.serverError(w, r, err)
		}
		return
	}
	app.putToast(r, "success", fmt.Sprintf("Link '%s' created successfully", createdLink.Title))
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func (app *application) registerPost(w http.ResponseWriter, r *http.Request) {
	var form models.RegisterDto

	err := app.decodePostForm(r, &form)
	if err != nil {
		app.logger.Error("an error occurred while decoding")
		app.clientError(w, http.StatusBadRequest)
		return
	}

	err = r.ParseForm()
	if err != nil {
		app.logger.Error("could not parse form: ", "error", err.Error())
		app.clientError(w, http.StatusBadRequest)
		return
	}

	dto := models.RegisterDto{
		Username: r.PostForm.Get("username"),
		Password: r.PostForm.Get("password"),
		Email:    r.PostForm.Get("email"),
		Fullname: r.PostForm.Get("fullname"),
	}

	dto.CheckField(validator.NotBlank(dto.Username), "username", models.CannotBeBlankField)
	dto.CheckField(validator.NotBlank(dto.Password), "password", models.CannotBeBlankField)
	dto.CheckField(validator.NotBlank(dto.Email), "email", models.CannotBeBlankField)
	dto.CheckField(validator.Matches(dto.Email, validator.EmailRX), "email", models.ValidEmail)

	if !dto.Valid() {
		app.clientError(w, http.StatusBadRequest)
		data := app.newTemplateData(r)
		data.Form = dto
		app.render(w, r, http.StatusOK, models.RegisterURL, data)
		return
	}

	err = app.userClient.Register(r.Context(), &dto)
	if err != nil {
		if errors.Is(err, models.UsernameAlreadyExistsError) {
			dto.AddFieldError("username", "username already exists")
			data := app.newTemplateData(r)
			data.Form = dto
			app.render(w, r, http.StatusBadRequest, models.RegisterURL, data)
		} else if errors.Is(err, models.EmailAlreadyExistsError) {
			dto.AddFieldError("email", "email already exists")
			data := app.newTemplateData(r)
			data.Form = dto
			app.render(w, r, http.StatusBadRequest, models.RegisterURL, data)
		} else {
			app.serverError(w, r, err)
		}
		return
	}
	//emailDto := email.EmailDto{
	//	Firstname:    dto.Username,
	//	To:           dto.Email,
	//	Token:        "",
	//	TemplatePath: "./ui/email-template/verify.html",
	//}
	//if err := app.emailHelper.SendEmail(emailDto, "Verify Your LinkLens Account"); err != nil {
	//	app.logger.Error("Failed to send verification email:", err)
	//	// Don't fail the registration, just log the error
	//}
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (app *application) loginPage(w http.ResponseWriter, r *http.Request) {
	pageData := app.newTemplate(r)
	pageData.Form = models.LoginDto{}

	pageData.Toast = app.getToast(r)
	app.render(w, r, http.StatusOK, "login.gohtml", pageData)
}

func (app *application) loginPost(w http.ResponseWriter, r *http.Request) {
	var form models.LoginDto

	err := app.decodePostForm(r, &form)
	if err != nil {
		app.logger.Error("an error occurred while decoding")
		app.clientError(w, http.StatusBadRequest)
		return
	}

	err = r.ParseForm()
	if err != nil {
		app.logger.Error(models.ErrorParsingForms, "error", err.Error())
		app.clientError(w, http.StatusBadRequest)
		return
	}

	dto := models.LoginDto{
		EmailUsername: r.PostForm.Get("email_username"),
		Password:      r.PostForm.Get("password"),
		RememberMe:    r.PostForm.Get("remember") == "on",
	}

	dto.CheckField(validator.NotBlank(dto.EmailUsername), "email_username", models.CannotBeBlankField)
	dto.CheckField(validator.NotBlank(dto.Password), "password", models.CannotBeBlankField)

	if !dto.Valid() {
		app.clientError(w, http.StatusBadRequest)
		data := app.newTemplateData(r)
		data.Form = dto
		app.render(w, r, http.StatusOK, "login.gohtml", data)
		return
	}

	userData, err := app.userClient.Login(r.Context(), &dto)

	if err != nil {
		if errors.Is(err, models.EmailUsernameInvalidError) {
			form.AddFieldError("email_username", "Invalid email or username")
			data := app.newTemplateData(r)
			data.Form = dto
			toastDto := map[string]interface{}{
				"Type":    "error",
				"Message": "Invalid email address or username",
			}
			app.sessionManager.Put(r.Context(), "toast", toastDto)
			http.Redirect(w, r, models.LoginURL, http.StatusFound)
		} else if errors.Is(err, models.InvalidCredentialsError) {
			data := app.newTemplateData(r)
			data.Form = dto
			toastDto := map[string]interface{}{
				"Type":    "error",
				"Message": "Invalid email or password",
			}
			app.sessionManager.Put(r.Context(), "toast", toastDto)
			http.Redirect(w, r, models.LoginURL, http.StatusFound)
		} else if errors.Is(err, models.AccountNotVerifiedError) {
			data := app.newTemplateData(r)
			data.Form = dto
			toastDto := map[string]interface{}{
				"Type":    "warn",
				"Message": "Account not verified yet, check your inbox and verify account!",
			}
			app.sessionManager.Put(r.Context(), "toast", toastDto)
			http.Redirect(w, r, models.LoginURL, http.StatusFound)
		} else {
			app.logger.Error(err.Error())
			app.serverError(w, r, err)
		}
		return
	}

	if dto.RememberMe {
		app.sessionManager.RememberMe(r.Context(), true)
	}

	err = app.sessionManager.RenewToken(r.Context())
	if err != nil {
		app.logger.Error(err.Error())
		app.serverError(w, r, err)
		return
	}
	app.putToast(r, "success", "Login successful")
	app.sessionManager.Put(r.Context(), "authenticatedUserID", userData.ID)
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func (app *application) googleLoginHandler(w http.ResponseWriter, r *http.Request) {
	state, err := auth.GenerateRandomState()
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	// Store state in session for validation later
	app.sessionManager.Put(r.Context(), "oauth_state", state)

	url := auth.GoogleOAuthConfig.AuthCodeURL(state)
	http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}

func (app *application) googleCallbackHandler(w http.ResponseWriter, r *http.Request) {
	// Verify state parameter
	storedState := app.sessionManager.GetString(r.Context(), "oauth_state")
	app.sessionManager.Remove(r.Context(), "oauth_state")

	if storedState != r.URL.Query().Get("state") {
		app.clientError(w, http.StatusBadRequest)
		return
	}

	// Exchange code for token
	code := r.URL.Query().Get("code")
	token, err := auth.GoogleOAuthConfig.Exchange(r.Context(), code)
	if err != nil {
		app.serverError(w, r, fmt.Errorf("failed to exchange token: %w", err))
		return
	}

	// Get user info from Google
	userInfo, err := auth.GetGoogleUserInfo(token)
	if err != nil {
		app.serverError(w, r, fmt.Errorf("failed to get user info: %w", err))
		return
	}

	// Find or create user in database
	userData, err := app.findOrCreateGoogleUser(r.Context(), userInfo)
	if err != nil {
		app.serverError(w, r, fmt.Errorf("failed to create user: %w", err))
		return
	}

	// Create session
	err = app.sessionManager.RenewToken(r.Context())
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	app.sessionManager.Put(r.Context(), "authenticatedUserID", userData.ID)
	app.putToast(r, "success", "Login successful with Google")

	// Redirect to dashboard or homepage
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (app *application) findOrCreateGoogleUser(ctx context.Context, userInfo *auth.GoogleUserInfo) (*ent.User, error) {
	// Check if user already exists with this Google ID
	existingUser, err := app.userClient.GetUserByProvider(ctx, "google", userInfo.ID)
	if err == nil && existingUser != nil {
		// Update last login
		existingUser.LastLogin = time.Now()
		// Update user in database
		return existingUser, nil
	}

	// Check if user exists with this email
	existingUser, err = app.userClient.GetUserByEmail(ctx, userInfo.Email)
	if err == nil && existingUser != nil {
		// Link Google account to existing user
		existingUser.Provider = "google"
		existingUser.ProviderID = userInfo.ID
		existingUser.EmailVerified = userInfo.VerifiedEmail
		existingUser.LastLogin = time.Now()
		// Update user in database
		return existingUser, nil
	}

	// Create new user
	registerDto := models.RegisterDto{
		Email:         userInfo.Email,
		Username:      userInfo.Email, // Use email as username initially
		Fullname:      userInfo.Name,
		Provider:      "google",
		ProviderID:    userInfo.ID,
		EmailVerified: userInfo.VerifiedEmail,
		AvatarURL:     userInfo.Picture,
	}

	// Create user without password
	userData, err := app.userClient.RegisterOAuth(ctx, &registerDto)
	if err != nil {
		return nil, err
	}

	return userData, nil
}

func (app *application) logoutHandler(w http.ResponseWriter, r *http.Request) {
	// Clear session
	app.sessionManager.Remove(r.Context(), "authenticatedUserID")
	app.sessionManager.Destroy(r.Context())

	app.putToast(r, "success", "You have been logged out successfully")
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (app *application) dashboard(w http.ResponseWriter, r *http.Request) {
	pageData := app.newTemplate(r)
	pageData.Form = models.CreateLinkDto{}

	userId := app.sessionManager.GetInt(r.Context(), "authenticatedUserID")

	userData, err := app.userClient.GetUserById(r.Context(), userId)
	if err != nil {
		app.serverError(w, r, err)
		return
	}
	links, err := app.linkClient.GetLinksByUser(r.Context(), userId)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	// Calculate total clicks
	totalClicks := 0
	for _, l := range links {
		totalClicks += l.ClickCount
	}

	// Count active links
	activeLinks := 0
	for _, l := range links {
		if l.Status == "active" {
			activeLinks++
		}
	}
	recentClicks, err := app.linkClient.GetRecentClicksByUser(r.Context(), userId)
	if err != nil {
		recentClicks = []*ent.Click{}
	}

	dashboardData := models.DashboardData{
		User:         userData,
		Profile:      userData.Edges.Profile,
		Links:        links,
		TotalClicks:  totalClicks,
		TotalLinks:   len(links),
		ActiveLinks:  activeLinks,
		RecentClicks: recentClicks,
	}

	pageData.Toast = app.getToast(r)
	pageData.DashboardData = dashboardData
	app.render(w, r, http.StatusOK, "dashboard.gohtml", pageData)
}

func (app *application) logout(w http.ResponseWriter, r *http.Request) {
	err := app.sessionManager.RenewToken(r.Context())
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	userId := app.sessionManager.GetInt(r.Context(), "authenticatedUserID")

	err = app.userClient.UpdateLastLogin(r.Context(), userId)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	app.sessionManager.Remove(r.Context(), "authenticatedUserID")

	toastDto := map[string]interface{}{
		"Type":    "success",
		"Message": "User logged out successfully.",
	}
	app.sessionManager.Put(r.Context(), "toast", toastDto)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (app *application) toggleLinkStatus(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		app.logger.Error(models.ErrorParsingForms, "error", err.Error())
		app.clientError(w, http.StatusBadRequest)
		return
	}

	idStr := r.PathValue("id")
	linkId, err := strconv.Atoi(idStr)
	if err != nil {
		app.clientError(w, http.StatusBadRequest)
		return
	}
	userId := app.sessionManager.GetInt(r.Context(), "authenticatedUserID")

	err = app.linkClient.ToggleLinkStatus(r.Context(), linkId, userId)
	if err != nil {
		if errors.Is(err, models.LinkIDNotFoundError) {
			toastDto := map[string]interface{}{
				"Type":    "error",
				"Message": "Link with this ID does not exist",
			}
			app.sessionManager.Put(r.Context(), "toast", toastDto)
		} else if errors.Is(err, models.FailedToUpdateLinkError) {
			toastDto := map[string]interface{}{
				"Type":    "error",
				"Message": "Failed to toggle status!",
			}
			app.sessionManager.Put(r.Context(), "toast", toastDto)
		} else {
			app.serverError(w, r, err)
		}
		return
	}

	app.putToast(r, "success", "Link status updated successfully")
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func (app *application) reOrderLink(w http.ResponseWriter, r *http.Request) {
	var reorderData struct {
		LinkIDs []int `json:"linkIds"`
	}

	if err := json.NewDecoder(r.Body).Decode(&reorderData); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	userId := app.sessionManager.GetInt(r.Context(), "authenticatedUserID")

	err := app.linkClient.ReOrderLink(r.Context(), reorderData, userId)
	if err != nil {
		app.serverError(w, r, err)
		return
	}
	app.putToast(r, "success", "Link reordered successfully")
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func (app *application) customize(w http.ResponseWriter, r *http.Request) {
	pageData := app.newTemplate(r)

	customizeData, err := app.customizeClient.Customize(r.Context(), app.sessionManager.GetInt(r.Context(), "authenticatedUserID"))
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	userId := app.sessionManager.GetInt(r.Context(), "authenticatedUserID")

	userData, err := app.userClient.GetUserById(r.Context(), userId)
	if err != nil {
		app.serverError(w, r, err)
		return
	}
	links, err := app.linkClient.GetLinksByUser(r.Context(), userId)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	// Calculate total clicks
	totalClicks := 0
	for _, l := range links {
		totalClicks += l.ClickCount
	}

	// Count active links
	activeLinks := 0
	for _, l := range links {
		if l.Status == "active" {
			activeLinks++
		}
	}

	recentClicks, err := app.linkClient.GetRecentClicksByUser(r.Context(), userId)
	if err != nil {
		recentClicks = []*ent.Click{}
	}

	dashboardData := models.DashboardData{
		User:         userData,
		Profile:      userData.Edges.Profile,
		Links:        links,
		TotalClicks:  totalClicks,
		TotalLinks:   len(links),
		ActiveLinks:  activeLinks,
		RecentClicks: recentClicks,
	}

	pageData.Customize = *customizeData
	pageData.DashboardData = dashboardData
	pageData.Toast = app.getToast(r)
	app.render(w, r, http.StatusOK, "customize.gohtml", pageData)
}

// Add to your handler file
func (app *application) settingsPage(w http.ResponseWriter, r *http.Request) {
	pageData := app.newTemplate(r)

	userId := app.sessionManager.GetInt(r.Context(), "authenticatedUserID")
	if userId == 0 {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Get settings data
	settingsData, err := app.settingsClient.GetSettingsData(r.Context(), userId)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	pageData.SettingsData = *settingsData
	pageData.Toast = app.getToast(r)

	app.render(w, r, http.StatusOK, "settings.gohtml", pageData)
}

func (app *application) updateSettings(w http.ResponseWriter, r *http.Request) {
	userId := app.sessionManager.GetInt(r.Context(), "authenticatedUserID")
	if userId == 0 {
		app.clientError(w, http.StatusUnauthorized)
		return
	}

	var request models.UpdateSettingsRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		app.clientError(w, http.StatusBadRequest)
		return
	}

	var err error
	switch request.Section {
	case "account":
		err = app.updateAccountSettings(w, r, userId, request.Settings)
	case "profile":
		err = app.updateProfileSettings(w, r, userId, request.Settings)
	case "preferences":
		err = app.updatePreferenceSettings(w, r, userId, request.Settings)
	default:
		app.clientError(w, http.StatusBadRequest)
		return
	}

	if err != nil {
		app.serverError(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Settings updated successfully",
	})
}

func (app *application) updateAccountSettings(w http.ResponseWriter, r *http.Request, userId int, settings map[string]interface{}) error {
	accountSettings := models.AccountSettings{
		Username: settings["username"].(string),
		FullName: settings["fullName"].(string),
	}

	return app.settingsClient.UpdateAccountSettings(r.Context(), userId, accountSettings)
}

func (app *application) updateProfileSettings(w http.ResponseWriter, r *http.Request, userId int, settings map[string]interface{}) error {
	profileSettings := models.ProfileSettings{
		DisplayName: settings["displayName"].(string),
		Bio:         settings["bio"].(string),
		Location:    settings["location"].(string),
		Website:     settings["website"].(string),
	}

	return app.settingsClient.UpdateProfileSettings(r.Context(), userId, profileSettings)
}

func (app *application) updatePreferenceSettings(w http.ResponseWriter, r *http.Request, userId int, settings map[string]interface{}) error {
	// Implement preference updates
	return nil
}

func (app *application) changePassword(w http.ResponseWriter, r *http.Request) {
	userId := app.sessionManager.GetInt(r.Context(), "authenticatedUserID")
	if userId == 0 {
		app.clientError(w, http.StatusUnauthorized)
		return
	}

	var request models.ChangePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		app.clientError(w, http.StatusBadRequest)
		return
	}

	if request.NewPassword != request.ConfirmPassword {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "New passwords do not match",
		})
		return
	}

	err := app.settingsClient.ChangePassword(r.Context(), userId, request.CurrentPassword, request.NewPassword)
	if err != nil {
		if errors.Is(err, models.InvalidCredentialsError) {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]interface{}{
				"success": false,
				"message": "Current password is incorrect",
			})
			return
		}
		app.serverError(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Password changed successfully",
	})
}

func (app *application) deleteAccount(w http.ResponseWriter, r *http.Request) {
	userId := app.sessionManager.GetInt(r.Context(), "authenticatedUserID")
	if userId == 0 {
		app.clientError(w, http.StatusUnauthorized)
		return
	}

	// Verify password
	var request struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		app.clientError(w, http.StatusBadRequest)
		return
	}

	// Verify password before deletion
	userData, err := app.userClient.GetUserById(r.Context(), userId)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	if userData.Password != "" {
		err = bcrypt.CompareHashAndPassword([]byte(userData.Password), []byte(request.Password))
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]interface{}{
				"success": false,
				"message": "Password is incorrect",
			})
			return
		}
	}

	err = app.settingsClient.DeleteAccount(r.Context(), userId)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	// Logout user
	app.sessionManager.Remove(r.Context(), "authenticatedUserID")
	app.sessionManager.Destroy(r.Context())

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":  true,
		"message":  "Account deleted successfully",
		"redirect": "/",
	})
}

func (app *application) exportData(w http.ResponseWriter, r *http.Request) {
	userId := app.sessionManager.GetInt(r.Context(), "authenticatedUserID")
	if userId == 0 {
		app.clientError(w, http.StatusUnauthorized)
		return
	}

	// Get user data for export
	userData, err := app.userClient.GetUserById(r.Context(), userId)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	links, err := app.linkClient.GetLinksByUser(r.Context(), userId)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	exportData := map[string]interface{}{
		"user":        userData,
		"links":       links,
		"exported_at": time.Now(),
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", "attachment; filename=linklens-export.json")

	if err := json.NewEncoder(w).Encode(exportData); err != nil {
		app.serverError(w, r, err)
	}
}
