package controller

import (
	"SO/config"
	"SO/database"
	"SO/model"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func CheckExisting(identity string) (model.User, error) {
	var DB = database.DB
	var user model.User
	if err := DB.Where("LOWER(user_name) = ?", strings.ToLower(identity)).First(&user); err.Error != nil {
		return user, err.Error
	}
	return user, nil
}

func CheckExistingMail(identity string) (model.User, error) {
	var DB = database.DB
	var user model.User
	if err := DB.Where("LOWER(email) = ?", strings.ToLower(identity)).First(&user).Error; err != nil {
		return user, err
	}
	return user, nil
}

func CheckComparePassword(hash string, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func CreateToken(user model.User) *jwt.Token {
	// Create the Claims
	claims := jwt.MapClaims{
		"id":       user.ID, // <--- lo agregamos acá
		"rol":      user.Rol,
		"username": user.UserName,
		"exp":      time.Now().Add(time.Hour * 72).Unix(),
	}

	// Create token
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
}

func Login(c *fiber.Ctx) error {

	var loginInput model.LoginInput
	var user model.User
	var err error

	if err = c.BodyParser(&loginInput); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "Invalid request",
		})
	}

	if strings.Contains(loginInput.Identity, "@") {
		// Validar el usuario (email)
		user, err = CheckExistingMail(loginInput.Identity)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"status":  "error",
				"message": "Usuario/Email o contraseña incorrectos",
			})
		}
	} else {
		// Validar el usuario (username)
		user, err = CheckExisting(loginInput.Identity)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"status":  "error",
				"message": "Usuario/Email o contraseña incorrectos",
			})
		}
	}

	/*
		if user.Rol == "player" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"status":  "error",
				"message": "La plataforma estará disponible próximamente",
			})
		}
	*/

	// Validar la contraseña
	if !CheckComparePassword(user.Password, loginInput.Password) {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"status":  "Error",
			"message": "Usuario/Email o contraseña incorrectos",
		})
	}

	token := CreateToken(user)

	// Genera el token y lo envia
	t, err := token.SignedString([]byte(config.SecretJWTKey))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "Error interno",
		})
	}

	/*
		// Creamos la cookie
		cookie := new(fiber.Cookie)
		cookie.Name = "token"                           // nombre de la cookie
		cookie.Value = t                                // valor (el token)
		cookie.Expires = time.Now().Add(72 * time.Hour) // expiración
		cookie.HTTPOnly = true                          // no accesible por JavaScript (más seguro)
		cookie.Secure = false                           // solo se envía por HTTPS
		cookie.SameSite = "Lax"                         // protección CSRF básica

		c.Cookie(cookie)
	*/

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":   "success",
		"message":  "Login ok!",
		"token":    t,
		"rol":      user.Rol,
		"id":       user.ID,
		"username": user.UserName,
	})
}
