package service

import (
	"crypto/tls"
	"os"
	"strconv"

	"github.com/go-mail/mail/v2"
	"github.com/sirupsen/logrus"
)

type EmailService struct {
	host string
	port int
	user string
	pass string
}

func NewEmailService() *EmailService {
	port, _ := strconv.Atoi(os.Getenv("SMTP_PORT"))

	return &EmailService{
		host: os.Getenv("SMTP_HOST"),
		port: port,
		user: os.Getenv("SMTP_USER"),
		pass: os.Getenv("SMTP_PASS"),
	}
}

func (s *EmailService) Send(to, subject, body string) {
	go func() {
		m := mail.NewMessage()
		m.SetHeader("From", s.user)
		m.SetHeader("To", to)
		m.SetHeader("Subject", subject)
		m.SetBody("text/html", body)

		d := mail.NewDialer(s.host, s.port, s.user, s.pass)

		d.StartTLSPolicy = mail.MandatoryStartTLS
		d.TLSConfig = &tls.Config{
			ServerName: s.host,
		}

		if err := d.DialAndSend(m); err != nil {
			logrus.WithError(err).Error("Email sending failed")
			return
		}

		logrus.Info("Email sent successfully")
	}()
}