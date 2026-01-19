package controller

import "golang.org/x/crypto/bcrypt"

func HashPassword(password string) (string, error) {
	passCifrate, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(passCifrate), err
}
