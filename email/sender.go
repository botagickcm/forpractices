package email

import (
	"crypto/tls"
	"fmt"
	"log"
	"net/smtp"
	"strings"

	"miniopractice/configs"
	"miniopractice/storage"
)

type EmailSender struct {
	config  *configs.Config
	auth    smtp.Auth
	storage *storage.MinioStorage
}

func NewEmailSender(storage *storage.MinioStorage) *EmailSender {
	cfg := configs.AppConfig

	auth := smtp.PlainAuth("", cfg.SMTPUser, cfg.SMTPPassword, cfg.SMTPHost)

	return &EmailSender{
		config:  cfg,
		auth:    auth,
		storage: storage,
	}
}

func (s *EmailSender) SendSimple(to, subject, body string) error {
	msg := fmt.Sprintf(
		"From: %s <%s>\r\n"+
			"To: %s\r\n"+
			"Subject: %s\r\n"+
			"\r\n"+
			"%s",
		s.config.FromName, s.config.FromEmail,
		to,
		subject,
		body,
	)

	return s.SendRaw(to, msg)
}

func (s *EmailSender) SendHTML(to, subject, htmlBody string) error {
	msg := fmt.Sprintf(
		"From: %s <%s>\r\n"+
			"To: %s\r\n"+
			"Subject: %s\r\n"+
			"MIME-Version: 1.0\r\n"+
			"Content-Type: text/html; charset=utf-8\r\n"+
			"\r\n"+
			"%s",
		s.config.FromName, s.config.FromEmail,
		to,
		subject,
		htmlBody,
	)

	return s.SendRaw(to, msg)
}

func (s *EmailSender) SendWithTemplate(to, subject, templateName string, data map[string]string) error {

	template, err := s.storage.LoadTemplate(templateName)
	if err != nil {
		return fmt.Errorf("шаблон не найден в MinIO: %w", err)
	}

	body := template
	for key, value := range data {
		body = strings.ReplaceAll(body, "{{"+key+"}}", value)
	}

	return s.SendHTML(to, subject, body)
}

func (s *EmailSender) SendRaw(to, message string) error {
	addr := fmt.Sprintf("%s:%d", s.config.SMTPHost, s.config.SMTPPort)

	client, err := smtp.Dial(addr)
	if err != nil {
		return fmt.Errorf("ошибка подключения: %w", err)
	}
	defer client.Close()

	tlsConfig := &tls.Config{ServerName: s.config.SMTPHost}
	if err = client.StartTLS(tlsConfig); err != nil {
		return fmt.Errorf("ошибка TLS: %w", err)
	}

	if err = client.Auth(s.auth); err != nil {
		return fmt.Errorf("ошибка аутентификации: %w", err)
	}

	if err = client.Mail(s.config.FromEmail); err != nil {
		return fmt.Errorf("ошибка отправителя: %w", err)
	}

	if err = client.Rcpt(to); err != nil {
		return fmt.Errorf("ошибка получателя: %w", err)
	}

	w, err := client.Data()
	if err != nil {
		return err
	}

	_, err = w.Write([]byte(message))
	if err != nil {
		return err
	}

	err = w.Close()
	if err != nil {
		return err
	}

	log.Printf("письмо отправлено пользователю %s", to)
	return nil
}
