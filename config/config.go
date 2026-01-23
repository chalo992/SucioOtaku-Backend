package config

import (
	"SO/model"
	"os"

	"github.com/joho/godotenv"
)

type ConfigDataBase struct {
	Host string
	Port string
	User string
	Pass string
	Name string
}

var SecretJWTKey string
var MailSender model.MailSender
var ConfigDB ConfigDataBase
var Config_URL_Origin string
var ServerHost string

func ConfigServer() {
	err := godotenv.Load(".env")
	if err != nil {
		panic(err)
	}

	ConfigDB.Host = os.Getenv("DB_HOST")
	ConfigDB.Port = os.Getenv("DB_PORT")
	ConfigDB.User = os.Getenv("DB_USER")
	ConfigDB.Pass = os.Getenv("DB_PASS")
	ConfigDB.Name = os.Getenv("DB_NAME")
	SecretJWTKey = os.Getenv("JWT_SECRET")
	MailSender.Host = os.Getenv("EMAIL_HOST")
	MailSender.Port = os.Getenv("EMAIL_PORT")
	MailSender.Username = os.Getenv("EMAIL_USERNAME")
	MailSender.Password = os.Getenv("EMAIL_PASSWORD")
	Config_URL_Origin = os.Getenv("ORIGIN_URL")
	ServerHost = os.Getenv("SERVER_HOST")

}
