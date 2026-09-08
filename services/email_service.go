package services

import (
	"github.com/bytedance/gopkg/util/logger"
	"github.com/dimmig/api/services/service_interfaces"
	"github.com/resend/resend-go/v2"
)

type EmailService struct {
	client *resend.Client
}

func NewEmailService(apiKey string) *EmailService {
	if apiKey == "" {
		logger.Error("Resend API key is not provided")
	}
	client := resend.NewClient(apiKey)
	return &EmailService{client: client}
}

func (s *EmailService) SendEmail(to, subject, htmlBody string) error {
	_, err := s.client.Emails.Send(&resend.SendEmailRequest{
		From:    "onboarding@resend.dev",
		To:      []string{to},
		Subject: subject,
		Html:    htmlBody,
	})
	return err
}

func (s *EmailService) SendEmailWithAttachment(to, subject, htmlBody string, attach service_interfaces.Attachment) error {
	_, err := s.client.Emails.Send(&resend.SendEmailRequest{
		From:    "onboarding@resend.dev",
		To:      []string{to},
		Subject: subject,
		Html:    htmlBody,
		Attachments: []*resend.Attachment{{
			Filename:    attach.Filename,
			Content:     attach.Content,
			ContentType: attach.ContentType,
		}},
	})
	return err
}
