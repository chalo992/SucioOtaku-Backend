package middleware

import (
	"SO/config"
	"SO/database"
	"SO/model"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func ValidarCodigoReset() fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"status":  "error",
				"message": "No estas autorizado para cambiar la contraseña de esta cuenta",
			})
		}

		// Extraer token del header (Formato: "Bearer <token>")
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"status":  "error",
				"message": "Formato de token inválido",
			})
		}
		tokenStr := parts[1]

		// Parsear token
		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
			return []byte(config.SecretJWTKey), nil
		})

		if err != nil || !token.Valid {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"status":  "error",
				"message": "No estas autorizado para cambiar la contraseña de esta cuenta",
			})
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"status":  "error",
				"message": "Claims inválidos",
			})
		}

		// Extraer email y código del token
		email, okEmail := claims["email"].(string)
		codigo, okCodigo := claims["codigo"].(string)

		if !okEmail || !okCodigo {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"status":  "error",
				"message": "Email o código faltantes en el token",
			})
		}

		// Buscar usuario por email
		var user model.User
		if err := database.DB.Where("LOWER(email) = ?", strings.ToLower(email)).First(&user).Error; err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"status":  "error",
				"message": "Usuario no encontrado",
			})
		}

		// Verificar el código hasheado
		if err := bcrypt.CompareHashAndPassword([]byte(user.ResetCode), []byte(codigo)); err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"status":  "error",
				"message": "No estas autorizado para cambiar la contraseña de esta cuenta",
			})
		}

		// Pasar el email al contexto para el handler final
		c.Locals("emailReset", email)
		return c.Next()
	}
}
