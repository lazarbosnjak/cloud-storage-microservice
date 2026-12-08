package mailhog

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"log/slog"
	"net"
	"net/smtp"
	"time"

	"auth-service/internal/startup/config"
)

//go:embed templates/*.template.html
var templateFS embed.FS

var templates = template.Must(template.ParseFS(templateFS, "templates/*.template.html"))

var ErrExecutingTemplate = errors.New("error executing html template")

type Server struct {
	config config.Config
}

func NewServer(config config.Config) *Server {
	return &Server{
		config: config,
	}
}

func (s *Server) sendMail(subject, body string, to []string) error {
	username := s.config.SMTP.Username
	password := s.config.SMTP.Password
	host := s.config.SMTP.Host
	port := s.config.SMTP.Port

	from := username + "@pouch.com"

	addr := net.JoinHostPort(host, port)
	var client *smtp.Client
	var err error
	for attempt := 1; attempt <= 2; attempt++ {
		client, err = dialSMTP(addr, host, 10*time.Second)
		if err == nil {
			break
		}
		if attempt == 1 {
			time.Sleep(500 * time.Millisecond)
		}
	}
	if err != nil {
		return fmt.Errorf("connect to mail server %s: %w", addr, err)
	}
	defer client.Close()

	// not needed for unencrypted
	_ = smtp.PlainAuth(
		"",
		username,
		password,
		host,
	)

	message := fmt.Sprintf("From: %s\r\n", username)
	message += fmt.Sprintf("To: %s\r\n", to)
	message += fmt.Sprintf("Subject: %s\r\n", subject)
	message += "Content-Type: text/html; charset=\"UTF-8\"\r\n"
	message += fmt.Sprintf("\r\n%s\r\n", body)

	err = smtp.SendMail(
		host+":"+port,
		nil,
		from,
		to,
		[]byte(message),
	)
	if err != nil {
		slog.Error("error sending mail", "err", err)
		return err
	}

	return nil
}

func dialSMTP(addr, host string, timeout time.Duration) (*smtp.Client, error) {
	conn, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		return nil, err
	}
	_ = conn.SetDeadline(time.Now().Add(timeout))
	return smtp.NewClient(conn, host)
}

func (s *Server) renderTemplate(name string, data any) (string, error) {
	var body bytes.Buffer
	if err := templates.ExecuteTemplate(&body, name, data); err != nil {
		return "", fmt.Errorf("%w %q: %w", ErrExecutingTemplate, name, err)
	}

	return body.String(), nil
}
