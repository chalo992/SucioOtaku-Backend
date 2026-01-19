package model

import (
	"encoding/base64"
	"fmt"
	"net/smtp"
)

type MailSender struct {
	Host     string
	Port     string
	Username string
	Password string
}

func (ms *MailSender) SendMail(to []string, subject, body string) error {
	address := fmt.Sprintf("%s:%s", ms.Host, ms.Port)
	auth := smtp.PlainAuth("", ms.Username, ms.Password, ms.Host)

	// Agregamos headers con UTF-8
	msg := []byte(fmt.Sprintf(
		"From: %s\r\n"+
			"To: %s\r\n"+
			"Subject: =?UTF-8?B?%s?=\r\n"+
			"Content-Type: text/plain; charset=\"UTF-8\"\r\n"+
			"\r\n%s\r\n",
		ms.Username,
		to[0],
		encodeBase64(subject),
		body,
	))

	if err := smtp.SendMail(address, auth, ms.Username, to, msg); err != nil {
		fmt.Println(err)
		return err
	}
	return nil
}

// Función auxiliar para codificar en base64 el Subject
func encodeBase64(s string) string {
	return base64.StdEncoding.EncodeToString([]byte(s))
}
