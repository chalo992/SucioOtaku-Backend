package middleware

import (
	"SO/config"
	"fmt"

	jwtware "github.com/gofiber/contrib/jwt"
	"github.com/gofiber/fiber/v2"
)

func ProtectedHandler() fiber.Handler {
	fmt.Println("ProtectedHandler middleware configured")
	return jwtware.New(jwtware.Config{
		SigningKey:   jwtware.SigningKey{Key: []byte(config.SecretJWTKey)},
		ContextKey:   "user",
		ErrorHandler: jwtError,
	})

}

func jwtError(c *fiber.Ctx, err error) error {
	fmt.Println("jwtError called with:", err)
	if err.Error() == "missing or malformed JWT" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "missing or malformed JWT",
		})
	}

	return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
		"status":  "Error",
		"message": "Invalid or expired JWT",
	})
}
