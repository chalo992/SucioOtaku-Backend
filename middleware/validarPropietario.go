package middleware

import (
	"fmt"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

func ValidarPropietario() fiber.Handler {
	return func(c *fiber.Ctx) error {
		userData := c.Locals("user")
		if userData == nil {
			fmt.Println("entra 1")
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"status":  "error",
				"message": "Token no presente o inválido",
			})
		}

		token, ok := userData.(*jwt.Token)
		if !ok {
			fmt.Println("entra 2")
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"status":  "error",
				"message": "Token inválido",
			})
		}
		claims := token.Claims.(jwt.MapClaims)

		// Extraemos el ID del usuario
		idToken, ok := claims["id"].(float64)
		if !ok {
			fmt.Println("entra 3")
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"status":  "error",
				"message": "No se pudo obtener el ID del usuario",
			})
		}

		idParam, err := strconv.Atoi(c.Params("id"))

		rol, ok := claims["rol"].(string)
		if !ok {
			fmt.Println("entra 4")
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"status":  "error",
				"message": "No se pudo obtener el ID del usuario",
			})
		}

		if err != nil {
			fmt.Println("entra 5")
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status":  "Error",
				"message": "Error al obtener el id del usuario",
			})
		}

		if uint(idParam) == uint(idToken) || rol == "admin" {
			return c.Next()
		}

		fmt.Println("entra 6")
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"status":  "Error",
			"message": "Usuario no autorizado",
		})
	}
}
