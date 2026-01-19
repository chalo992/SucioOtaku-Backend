package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

func ExtractRolAdmin(c *fiber.Ctx) error {

	userData := c.Locals("user")
	if userData == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"status":  "error",
			"message": "Token no presente o inválido",
		})
	}

	token, ok := userData.(*jwt.Token)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"status":  "error",
			"message": "Token inválido",
		})
	}
	claims := token.Claims.(jwt.MapClaims)

	// Extraemos el ID del usuario
	rol, ok := claims["rol"].(string)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"status":  "error",
			"message": "No se pudo obtener el ID del usuario",
		})
	}

	if rol != "admin" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"status":  "error",
			"message": "Acceso denegado, solo se permiten usuarios de rango admin",
		})
	}
	return c.Next()
}
