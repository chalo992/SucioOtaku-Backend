package middleware

import (
	"SO/database"
	"SO/model"

	"SO/controller"
	"encoding/json"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
)

func ValidarSesionMiddleware(c *fiber.Ctx) error {
	bodyBytes := c.Body()
	// Intentar parsear JSON
	var body struct {
		Puntos       int    `json:"puntos"`
		Token        string `json:"token"`
		SessionToken string `json:"session_token"`
	}

	if err := json.Unmarshal(bodyBytes, &body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "Body inválido JSON",
		})
	}

	user, err := controller.ObtenerUsuarioDesdeTokenBody(body.Token)
	if err != nil {

		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"status":  "Error",
			"message": err,
		})
	}
	db := database.DB
	tipo := c.Params("tipo")

	var session model.GameSession
	if err := db.Where("token = ? AND user_id = ? AND game_mode = ? AND used = false AND expires_at > ?", body.SessionToken, user.ID, tipo, time.Now()).First(&session).Error; err != nil {
		fmt.Println("entra 2")
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"status":  "Error",
			"message": "Sesión de juego inválida o expirada",
		})
	}

	session.Used = true
	_ = db.Save(&session)

	jsonBody, err := json.Marshal(body)
	if err != nil {

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "No se pudo reserializar el body",
		})
	}
	c.Request().SetBody(jsonBody)

	return c.Next()
}
