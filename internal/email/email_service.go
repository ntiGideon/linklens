package email

import (
	"bytes"
	"fmt"
	"html/template"
	"log"
	"path/filepath"
	"time"
)

// EmailDto represents the data needed to send an email
type EmailDto struct {
	Firstname    string
	To           string
	Subject      string
	Token        string
	TemplatePath string
	Data         interface{}
}

// TemplateData represents the base template data
type TemplateData struct {
	Firstname   string
	Token       string
	CurrentYear int
	AppName     string
	AppURL      string
	SupportURL  string
}

// EmailService handles all email operations
type EmailService struct {
	FromAddress string
	Service     EmailSender
	TemplateDir string
}

// EmailSender interface defines the contract for email sending
type EmailSender interface {
	SendEmail(to, subject, htmlContent, plainTextContent string) error
}

// NewEmailService creates a new email service
func NewEmailService(connectionString, fromAddress, templateDir string) (*EmailService, error) {
	// Try to create Azure email service first
	//azureService, err := NewAzureEmailService(connectionString, fromAddress)
	//if err != nil {
	//	return nil, fmt.Errorf("failed to create Azure email service: %w", err)
	//}

	return &EmailService{
		FromAddress: fromAddress,
		Service:     nil,
		TemplateDir: templateDir,
	}, nil
}

// SendEmail sends an email using the provided template and data
func (es *EmailService) SendEmail(dto *EmailDto) error {
	// Load and parse the HTML template
	htmlContent, err := es.loadTemplate(dto.TemplatePath+".html", dto.Data)
	if err != nil {
		return fmt.Errorf("failed to load HTML template: %w", err)
	}

	// Load and parse the plain text template
	textContent, err := es.loadTemplate(dto.TemplatePath+".txt", dto.Data)
	if err != nil {
		// If text template doesn't exist, create a simple fallback
		textContent = es.createFallbackTextContent(dto)
	}

	// Send the email
	err = es.Service.SendEmail(dto.To, dto.Subject, htmlContent, textContent)
	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	log.Printf("Successfully sent email to: %s", dto.To)
	return nil
}

// loadTemplate loads and parses an email template
func (es *EmailService) loadTemplate(templatePath string, data interface{}) (string, error) {
	// Try to load from the provided path first
	tmpl, err := template.ParseFiles(templatePath)
	if err != nil {
		// If file doesn't exist, try from template directory
		fullPath := filepath.Join(es.TemplateDir, templatePath)
		tmpl, err = template.ParseFiles(fullPath)
		if err != nil {
			// Use built-in template as fallback
			return es.getBuiltInTemplate(templatePath, data)
		}
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}

	return buf.String(), nil
}

// createFallbackTextContent creates a simple text version of the email
func (es *EmailService) createFallbackTextContent(dto *EmailDto) string {
	baseData, ok := dto.Data.(TemplateData)
	if !ok {
		baseData = TemplateData{
			Firstname:   dto.Firstname,
			Token:       dto.Token,
			CurrentYear: time.Now().Year(),
			AppName:     "LinkLens",
			AppURL:      "https://your-linklens-domain.com",
			SupportURL:  "https://your-linklens-domain.com/support",
		}
	}

	switch filepath.Base(dto.TemplatePath) {
	case "verification":
		return fmt.Sprintf(`Hello %s!

Please verify your email address by visiting: %s/verify-email?token=%s

This verification link will expire in 24 hours.

Thank you,
The LinkLens Team`, baseData.Firstname, baseData.AppURL, baseData.Token)

	case "password_reset":
		return fmt.Sprintf(`Hello %s!

You requested to reset your password. Click here to reset: %s/reset-password?token=%s

This link will expire in 1 hour.

If you didn't request this, please ignore this email.

Best regards,
The LinkLens Team`, baseData.Firstname, baseData.AppURL, baseData.Token)

	default:
		return fmt.Sprintf("Hello %s!\n\n%s\n\nBest regards,\nThe LinkLens Team",
			baseData.Firstname, dto.Subject)
	}
}

// getBuiltInTemplate provides fallback templates
func (es *EmailService) getBuiltInTemplate(templateName string, data interface{}) (string, error) {
	baseData, ok := data.(TemplateData)
	if !ok {
		baseData = TemplateData{
			CurrentYear: time.Now().Year(),
			AppName:     "LinkLens",
			AppURL:      "https://your-linklens-domain.com",
		}
	}

	templates := map[string]string{
		"verification.html": fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <style>
        body { font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background: #701C1C; color: #F0EAD6; padding: 20px; text-align: center; border-radius: 10px 10px 0 0; }
        .content { background: #F0EAD6; padding: 30px; border-radius: 0 0 10px 10px; }
        .button { background: #701C1C; color: #F0EAD6; padding: 12px 30px; text-decoration: none; border-radius: 5px; display: inline-block; }
        .footer { text-align: center; margin-top: 30px; font-size: 12px; color: #666; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>Verify Your Email Address</h1>
        </div>
        <div class="content">
            <h2>Hello %s!</h2>
            <p>Thank you for signing up for %s! To complete your registration, please verify your email address by clicking the button below:</p>
            
            <p style="text-align: center; margin: 30px 0;">
                <a href="%s/verify-email?token=%s" class="button">Verify Email Address</a>
            </p>
            
            <p>This verification link will expire in 24 hours.</p>
            
            <p>If you didn't create an account with %s, please ignore this email.</p>
            
            <div class="footer">
                <p>&copy; %d %s. All rights reserved.</p>
                <p><a href="%s/support">Contact Support</a></p>
            </div>
        </div>
    </div>
</body>
</html>`, baseData.Firstname, baseData.AppName, baseData.AppURL, baseData.Token,
			baseData.AppName, baseData.CurrentYear, baseData.AppName, baseData.AppURL),

		"password_reset.html": fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <style>
        body { font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background: #701C1C; color: #F0EAD6; padding: 20px; text-align: center; border-radius: 10px 10px 0 0; }
        .content { background: #F0EAD6; padding: 30px; border-radius: 0 0 10px 10px; }
        .button { background: #701C1C; color: #F0EAD6; padding: 12px 30px; text-decoration: none; border-radius: 5px; display: inline-block; }
        .footer { text-align: center; margin-top: 30px; font-size: 12px; color: #666; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>Reset Your Password</h1>
        </div>
        <div class="content">
            <h2>Hello %s!</h2>
            <p>We received a request to reset your password for your %s account.</p>
            
            <p>To reset your password, click the button below:</p>
            
            <p style="text-align: center; margin: 30px 0;">
                <a href="%s/reset-password?token=%s" class="button">Reset Password</a>
            </p>
            
            <p>This password reset link will expire in 1 hour.</p>
            
            <p>If you didn't request this change, please ignore this email.</p>
            
            <div class="footer">
                <p>&copy; %d %s. All rights reserved.</p>
                <p><a href="%s/support">Contact Support</a></p>
            </div>
        </div>
    </div>
</body>
</html>`, baseData.Firstname, baseData.AppName, baseData.AppURL, baseData.Token,
			baseData.CurrentYear, baseData.AppName, baseData.AppURL),
	}

	templateContent, exists := templates[filepath.Base(templateName)]
	if !exists {
		return "", fmt.Errorf("template not found: %s", templateName)
	}

	return templateContent, nil
}
