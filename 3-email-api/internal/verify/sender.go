package verify

import (
	"email-api/configs"
	"net"
	"net/smtp"

	"github.com/jordan-wright/email"
)

func sendLink(conf *configs.Config, to, hash string) error {
	link := "http://localhost:8081/verify/" + hash

	e := email.NewEmail()
	e.From = conf.Email
	e.To = []string{to}
	e.Subject = "Подтвердите email"
	e.Text = []byte("Для подтверждения перейдите по ссылке: " + link)

	host, _, err := net.SplitHostPort(conf.Address)
	if err != nil {
		return err
	}
	auth := smtp.PlainAuth("", conf.Email, conf.Password, host)

	return e.Send(conf.Address, auth)
}
