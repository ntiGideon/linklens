package email

import (
	"os"
	"time"
)

// EmailHelper provides a simplified interface matching your preferred structure
type EmailHelper struct {
	service *EmailService
}

// NewEmailHelper creates a new email helper
func NewEmailHelper() (*EmailHelper, error) {
	connectionString := os.Getenv("EMAIL_CONNECTION_STRING")
	fromAddress := os.Getenv("MAIL_FROM")
	templateDir := "templates/email/"

	service, err := NewEmailService(connectionString, fromAddress, templateDir)
	if err != nil {
		return nil, err
	}

	return &EmailHelper{
		service: service,
	}, nil
}

// SendEmail sends an email using your preferred method signature
func (eh *EmailHelper) SendEmail(emailDto *EmailDto, subject string) error {
	// Ensure we have proper template data
	templateData := TemplateData{
		Firstname:   emailDto.Firstname,
		Token:       emailDto.Token,
		CurrentYear: time.Now().Year(),
		AppName:     "LinkLens",
		AppURL:      os.Getenv("APP_URL"),
		SupportURL:  os.Getenv("APP_URL") + "/support",
	}

	// Update the EmailDto with the subject and data
	emailDto.Subject = subject
	emailDto.Data = templateData

	return eh.service.SendEmail(emailDto)
}

// SendVerificationEmail sends an email verification email
func (eh *EmailHelper) SendVerificationEmail(to, firstname, token string) error {
	emailDto := &EmailDto{
		Firstname:    firstname,
		To:           to,
		Token:        token,
		TemplatePath: "verification",
	}

	return eh.SendEmail(emailDto, "Verify Your LinkLens Account")
}

// SendPasswordResetEmail sends a password reset email
func (eh *EmailHelper) SendPasswordResetEmail(to, firstname, token string) error {
	emailDto := &EmailDto{
		Firstname:    firstname,
		To:           to,
		Token:        token,
		TemplatePath: "password_reset",
	}

	return eh.SendEmail(emailDto, "Reset Your LinkLens Password")
}
