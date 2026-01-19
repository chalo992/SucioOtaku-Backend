package controller

import (
	"SO/config"
	"SO/database"
	"SO/model"
	"errors"
	"fmt"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

func ObtenerUser(c *fiber.Ctx) (*model.User, bool) {
	// Obtener el token de usuario del contexto
	db := database.DB
	var user model.User
	userToken, ok := c.Locals("user").(*jwt.Token)
	if !ok {
		return &user, ok
	}

	// Obtener los claims
	claims, ok := userToken.Claims.(jwt.MapClaims)
	if !ok {
		return &user, ok
	}

	userId := claims["id"]

	parsedID, err := strconv.ParseUint(fmt.Sprintf("%v", userId), 10, 64)
	if err != nil {
		return &user, false
	}

	if err := db.First(&user, uint(parsedID)).Error; err != nil {
		return &user, false
	}

	return &user, true
}

func ObtenerUsuarioDesdeTokenBody(tokenString string) (*model.User, error) {
	var jwtSecret = []byte(config.SecretJWTKey) // debe coincidir con la del login
	// Parsear y validar el token
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Verificar método de firma
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {

			return nil, errors.New("método de firma inválido")
		}

		return jwtSecret, nil
	})
	if err != nil || !token.Valid {

		return nil, errors.New("token inválido")
	}

	// Obtener claims
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {

		return nil, errors.New("no se pudieron leer los claims del token")
	}

	// Obtener user_id
	userIDFloat, ok := claims["id"].(float64)
	if !ok {

		return nil, errors.New("el token no contiene un ID de usuario válido")
	}
	userID := uint(userIDFloat)

	// Buscar usuario
	db := database.DB
	var user model.User
	if err := db.First(&user, userID).Error; err != nil {
		return nil, errors.New("usuario no encontrado")
	}

	return &user, nil
}
