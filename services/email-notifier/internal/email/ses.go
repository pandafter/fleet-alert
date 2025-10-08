package email

import (
	"context"
	"fmt"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ses"
	"github.com/aws/aws-sdk-go-v2/service/ses/types"
)

type Sender interface {
	Send(ctx context.Context, to, subject, body string) (string, error)
	SendHTML(ctx context.Context, to, subject, htmlBody, textBody string) (string, error)
}

type SESSender struct {
	Client  *ses.Client
	From    string
	Mode    string // "ses" | "stdout"
}

func NewSESSender(client *ses.Client, from string) *SESSender {
	mode := os.Getenv("EMAIL_TRANSPORT")
	if mode == "" {
		mode = "ses"
	}
	return &SESSender{Client: client, From: from, Mode: mode}
}

func (s *SESSender) Send(ctx context.Context, to, subject, body string) (string, error) {
	if s.Mode == "stdout" {
		fmt.Printf("MOCK EMAIL to=%s subject=%s body=%s\n", to, subject, body)
		return "stdout-message-id", nil
	}
	out, err := s.Client.SendEmail(ctx, &ses.SendEmailInput{
		Source: aws.String(s.From),
		Destination: &types.Destination{
			ToAddresses: []string{to},
		},
		Message: &types.Message{
			Subject: &types.Content{
				Data: aws.String(subject),
			},
			Body: &types.Body{
				Text: &types.Content{
					Data: aws.String(body),
				},
			},
		},
	})

	if err != nil {
		return "", err
	}
	return aws.ToString(out.MessageId), nil
}

func (s *SESSender) SendHTML(ctx context.Context, to, subject, htmlBody, textBody string) (string, error) {
	if s.Mode == "stdout" {
		fmt.Printf("MOCK EMAIL to=%s subject=%s\nHTML Body:\n%s\nText Body:\n%s\n", to, subject, htmlBody, textBody)
		return "stdout-message-id", nil
	}
	
	out, err := s.Client.SendEmail(ctx, &ses.SendEmailInput{
		Source: aws.String(s.From),
		Destination: &types.Destination{
			ToAddresses: []string{to},
		},
		Message: &types.Message{
			Subject: &types.Content{
				Data: aws.String(subject),
			},
			Body: &types.Body{
				Html: &types.Content{
					Data: aws.String(htmlBody),
				},
				Text: &types.Content{
					Data: aws.String(textBody),
				},
			},
		},
	})

	if err != nil {
		return "", err
	}
	return aws.ToString(out.MessageId), nil
}
