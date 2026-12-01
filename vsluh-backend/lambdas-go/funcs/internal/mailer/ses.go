// Package mailer отправляет письма через Amazon SES.
package mailer

import (
	"context"
	"fmt"
	"mime"
	"net/mail"

	common "common/mail"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"github.com/aws/aws-sdk-go-v2/service/sesv2/types"
)

// SES — отправитель. Пустой From — почта выключена, Ready() вернёт false.
type SES struct {
	client *sesv2.Client
	from   string
}

// SenderName — имя отправителя в ящике получателя.
const SenderName = "ВСЛУХ"

// New принимает голый адрес отправителя (noreply@vsluh.club): пробелы в значении
// параметра SAM режет. Имя кодируется по RFC 2047 — SES не принимает не-ASCII
// в заголовке как есть.
func New(client *sesv2.Client, from string) (*SES, error) {
	if from == "" {
		return &SES{}, nil
	}
	addr, err := mail.ParseAddress(from)
	if err != nil {
		return &SES{}, fmt.Errorf("parse EMAIL_FROM %q: %w", from, err)
	}
	encoded := mime.BEncoding.Encode("utf-8", SenderName) + " <" + addr.Address + ">"
	return &SES{client: client, from: encoded}, nil
}

func (s *SES) Ready() bool {
	return s != nil && s.from != ""
}

// Send отправляет письмо одному адресату.
func (s *SES) Send(ctx context.Context, to string, msg common.Message) error {
	_, err := s.client.SendEmail(ctx, &sesv2.SendEmailInput{
		FromEmailAddress: aws.String(s.from),
		Destination:      &types.Destination{ToAddresses: []string{to}},
		Content: &types.EmailContent{Simple: &types.Message{
			Subject: &types.Content{Data: aws.String(msg.Subject), Charset: aws.String("UTF-8")},
			Body: &types.Body{
				Text: &types.Content{Data: aws.String(msg.Text), Charset: aws.String("UTF-8")},
				Html: &types.Content{Data: aws.String(msg.HTML), Charset: aws.String("UTF-8")},
			},
		}},
	})
	if err != nil {
		return fmt.Errorf("ses send: %w", err)
	}
	return nil
}
