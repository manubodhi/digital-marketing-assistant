package mailer

import (
	"context"
	"fmt"
	"log"
	"net/url"
)

// Sender defines transactional auth & workspace email delivery.
type Sender interface {
	SendEmailVerification(ctx context.Context, toEmail, fullName, token string) error
	SendPasswordReset(ctx context.Context, toEmail, fullName, token string) error
	SendWorkspaceInvitation(ctx context.Context, toEmail, workspaceName, role, token string) error
}

// LogSender outputs verification, reset, and invite links to logs for local development.
type LogSender struct {
	frontendURL string
}

func NewLogSender(frontendURL string) *LogSender {
	return &LogSender{frontendURL: frontendURL}
}

func (s *LogSender) SendEmailVerification(ctx context.Context, toEmail, fullName, token string) error {
	link := fmt.Sprintf("%s/verify-email?token=%s", s.frontendURL, url.QueryEscape(token))
	log.Printf("[MAILER] Email Verification for %s <%s>: %s", fullName, toEmail, link)
	return nil
}

func (s *LogSender) SendPasswordReset(ctx context.Context, toEmail, fullName, token string) error {
	link := fmt.Sprintf("%s/reset-password?token=%s", s.frontendURL, url.QueryEscape(token))
	log.Printf("[MAILER] Password Reset for %s <%s>: %s", fullName, toEmail, link)
	return nil
}

func (s *LogSender) SendWorkspaceInvitation(ctx context.Context, toEmail, workspaceName, role, token string) error {
	link := fmt.Sprintf("%s/accept-invite?token=%s", s.frontendURL, url.QueryEscape(token))
	log.Printf("[MAILER] Workspace Invitation to %s (%s) for <%s>: %s", workspaceName, role, toEmail, link)
	return nil
}
