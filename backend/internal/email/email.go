package email

import (
	"fmt"
	"net/smtp"
)

type Config struct {
	Host     string
	Port     string
	User     string
	Password string
	From     string
}

type Sender struct {
	cfg  Config
	auth smtp.Auth
}

func NewSender(cfg Config) *Sender {
	auth := smtp.PlainAuth("", cfg.User, cfg.Password, cfg.Host)
	return &Sender{cfg: cfg, auth: auth}
}

func (s *Sender) SendInvite(toEmail, token, baseURL string) error {
	setupURL := fmt.Sprintf("%s/setup-account/%s", baseURL, token)

	subject := "You're invited to Grillomillo!"
	body := fmt.Sprintf(`Hey there!

You've been invited to join Grillomillo. Click the link below to set up your account:

%s

This link expires in 48 hours.

See you soon!`, setupURL)

	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s",
		s.cfg.From, toEmail, subject, body)

	addr := fmt.Sprintf("%s:%s", s.cfg.Host, s.cfg.Port)
	return smtp.SendMail(addr, s.auth, s.cfg.From, []string{toEmail}, []byte(msg))
}
