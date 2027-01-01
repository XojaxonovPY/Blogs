package service

import (
	"backend/core"
	"crypto/rand"
	"fmt"
	"log/slog"
	"math/big"
	"net/smtp"
)

type EmailService struct {
	from     string
	password string
	smtpHost string
	smtpPort string
}

func NewEmailService(cfg *core.Config) *EmailService {
	return &EmailService{
		from:     cfg.EmailUser,
		password: cfg.EmailPassword,
		smtpHost: cfg.EmailHost,
		smtpPort: cfg.EmailPort,
	}
}

func GenerateCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(900000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()+100000), nil
}

func (s *EmailService) SendVerificationCode(toEmail, code string) {
	auth := smtp.PlainAuth("", s.from, s.password, s.smtpHost)
	subject := "Subject: Verification Code\r\n"
	mime := "MIME-version: 1.0;\r\nContent-Type: text/html; charset=\"UTF-8\";\r\n\r\n"
	body := fmt.Sprintf(`
		<div style="font-family: Arial, sans-serif; padding: 20px;">
			<h2>Your verification code</h2>
			<p>You have to input this code to register:</p>
			<h1 style="color: #2563eb; letter-spacing: 5px;">%s</h1>
			<p style="color: #666;">Code only 5 minute active.</p>
		</div>
	`, code)

	message := []byte(subject + mime + body)
	addr := s.smtpHost + ":" + s.smtpPort
	err := smtp.SendMail(addr, auth, s.from, []string{toEmail}, message)
	if err != nil {
		slog.Error(err.Error())
	}
}
