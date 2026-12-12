package auth

import (
	"context"
	"fmt"
	"net/smtp"
	"os"
)

type SMTPDelivery struct {
	Host      string
	Auth      smtp.Auth
	From      string
	PublicURL string
}

func NewDeliveryFromEnv() Delivery {
	host := os.Getenv("SMTP_HOST")
	from := os.Getenv("SMTP_FROM")
	publicURL := os.Getenv("PUBLIC_APP_URL")
	if host == "" || from == "" || publicURL == "" {
		return NullDelivery{}
	}
	var auth smtp.Auth
	if username := os.Getenv("SMTP_USERNAME"); username != "" {
		auth = smtp.PlainAuth("", username, os.Getenv("SMTP_PASSWORD"), host)
	}
	return SMTPDelivery{Host: host, Auth: auth, From: from, PublicURL: publicURL}
}

func (d SMTPDelivery) SendActivation(ctx context.Context, email, token string) error {
	return d.send(ctx, email, "Activate your Vaultech account", fmt.Sprintf("Activate your account: %s/activate?token=%s\n", d.PublicURL, token))
}

func (d SMTPDelivery) SendPasswordReset(ctx context.Context, email, token string) error {
	return d.send(ctx, email, "Reset your Vaultech password", fmt.Sprintf("Reset your password: %s/reset?token=%s\n", d.PublicURL, token))
}

func (d SMTPDelivery) SendEmailVerification(ctx context.Context, email, token string) error {
	return d.send(ctx, email, "Verify your Vaultech email", fmt.Sprintf("Verify your email: %s/verify-email?token=%s\n", d.PublicURL, token))
}

func (d SMTPDelivery) send(ctx context.Context, email, subject, body string) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	message := []byte("To: " + email + "\r\nSubject: " + subject + "\r\n\r\n" + body)
	return smtp.SendMail(d.Host, d.Auth, d.From, []string{email}, message)
}
