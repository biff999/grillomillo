package email

import (
	"fmt"
	"log"
	"net"
	"net/smtp"
	"time"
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

	subject := "Du wurdest zu Grillomillo eingeladen!"
	body := fmt.Sprintf(`Hey!

Du wurdest eingeladen, Grillomillo beizutreten. Klicke auf den folgenden Link, um dein Konto einzurichten:

%s

Dieser Link ist 48 Stunden gültig.

Bis bald!`, setupURL)

	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s",
		s.cfg.From, toEmail, subject, body)

	addr := fmt.Sprintf("%s:%s", s.cfg.Host, s.cfg.Port)
	log.Printf("SMTP: connecting to %s", addr)

	// Test raw TCP connection first
	conn, err := net.DialTimeout("tcp", addr, 10*time.Second)
	if err != nil {
		return fmt.Errorf("SMTP TCP dial failed: %w", err)
	}
	conn.Close()
	log.Printf("SMTP: TCP connection OK, sending mail via STARTTLS")

	err = smtp.SendMail(addr, s.auth, s.cfg.From, []string{toEmail}, []byte(msg))
	if err != nil {
		return fmt.Errorf("SMTP SendMail failed: %w", err)
	}
	return nil
}

func (s *Sender) SendEventReminder(toEmail, userName, eventTitle, eventDate, eventLocation string) error {
	subject := fmt.Sprintf("Erinnerung: %s in einer Woche", eventTitle)

	locationLine := ""
	if eventLocation != "" {
		locationLine = fmt.Sprintf("\nOrt: %s", eventLocation)
	}

	body := fmt.Sprintf(`Hey %s!

Erinnerung: Das Event „%s" findet in einer Woche statt.

Datum: %s%s

Bis bald!`, userName, eventTitle, eventDate, locationLine)

	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s",
		s.cfg.From, toEmail, subject, body)

	addr := fmt.Sprintf("%s:%s", s.cfg.Host, s.cfg.Port)
	return smtp.SendMail(addr, s.auth, s.cfg.From, []string{toEmail}, []byte(msg))
}

func (s *Sender) SendBirthdayNotification(toEmail, recipientName, birthdayUserName string) error {
	subject := fmt.Sprintf("%s hat heute Geburtstag!", birthdayUserName)

	body := fmt.Sprintf(`Hey %s!

%s hat heute Geburtstag! Vergiss nicht zu gratulieren!

Bis bald!`, recipientName, birthdayUserName)

	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s",
		s.cfg.From, toEmail, subject, body)

	addr := fmt.Sprintf("%s:%s", s.cfg.Host, s.cfg.Port)
	return smtp.SendMail(addr, s.auth, s.cfg.From, []string{toEmail}, []byte(msg))
}

func (s *Sender) SendPasswordReset(toEmail, token, baseURL string) error {
	resetURL := fmt.Sprintf("%s/reset-password/%s", baseURL, token)

	subject := "Passwort zurücksetzen – Grillomillo"
	body := fmt.Sprintf(`Hey!

Du hast angefordert, dein Passwort bei Grillomillo zurückzusetzen. Klicke auf den folgenden Link:

%s

Dieser Link ist 1 Stunde gültig. Falls du das nicht warst, kannst du diese E-Mail ignorieren.

Bis bald!`, resetURL)

	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s",
		s.cfg.From, toEmail, subject, body)

	addr := fmt.Sprintf("%s:%s", s.cfg.Host, s.cfg.Port)

	err := smtp.SendMail(addr, s.auth, s.cfg.From, []string{toEmail}, []byte(msg))
	if err != nil {
		return fmt.Errorf("SMTP SendMail failed: %w", err)
	}
	return nil
}

func (s *Sender) SendBackupFailed(toEmail, userName, errMsg string) error {
	subject := "Backup fehlgeschlagen – Grillomillo"
	body := fmt.Sprintf(`Hey %s!

Das wöchentliche Backup von Grillomillo ist fehlgeschlagen:

%s

Bitte prüfe die Backup-Einstellungen in der App und starte das Backup bei Bedarf manuell.`, userName, errMsg)

	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s",
		s.cfg.From, toEmail, subject, body)

	addr := fmt.Sprintf("%s:%s", s.cfg.Host, s.cfg.Port)
	return smtp.SendMail(addr, s.auth, s.cfg.From, []string{toEmail}, []byte(msg))
}
