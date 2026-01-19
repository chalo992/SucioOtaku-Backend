package controller

import (
	"SO/database"
	"SO/model"
	"encoding/json"
	"fmt"

	"github.com/gofiber/fiber/v2"
)

func SumarAdivinaElAnime(c *fiber.Ctx) error {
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

	user, err := ObtenerUsuarioDesdeTokenBody(body.Token)
	if err != nil {
		fmt.Println("entra token invalido")
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"status":  "Error",
			"message": err.Error(),
		})
	}

	db := database.DB

	// Actualizar los puntos

	user.PuntosAnime += body.Puntos

	if user.Point+body.Puntos < 0 {
		user.Point = 0
	} else {
		user.Point += body.Puntos
	}

	if err := db.Model(&user).Updates(map[string]interface{}{
		"puntos_anime": user.PuntosAnime,
		"point":        user.Point,
	}).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al actualizar los puntos",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "Success",
		"message": "Puntos cargados correctamente",
	})
}

func SumarAdivinaElPersonaje(c *fiber.Ctx) error {

	bodyBytes := c.Body()
	// Intentar parsear JSON
	var body struct {
		Puntos       int    `json:"puntos"`
		Token        string `json:"token"`
		SessionToken string `json:"session_token"`
	}

	if err := json.Unmarshal(bodyBytes, &body); err != nil {
		fmt.Println("entra 1")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "Body inválido JSON",
		})
	}

	user, err := ObtenerUsuarioDesdeTokenBody(body.Token)
	if err != nil {
		fmt.Println("entra token invalido")
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"status":  "Error",
			"message": err.Error(),
		})
	}

	db := database.DB

	user.PuntosPersonaje += body.Puntos
	if user.Point+body.Puntos < 0 {
		user.Point = 0
	} else {
		user.Point += body.Puntos
	}

	result := db.Model(&model.User{}).Where("id = ?", user.ID).Updates(map[string]interface{}{
		"puntos_personaje": user.PuntosPersonaje,
		"point":            user.Point,
	})

	if result.Error != nil {
		fmt.Println("entra al err != nil despues de sumar pts")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al sumar los puntos",
		})
	}

	fmt.Println("suma pts")
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "Succes",
		"message": "Puntos cargados correctamente",
	})

}

func SumarAnimePorGenero(c *fiber.Ctx) error {
	db := database.DB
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

	user, err := ObtenerUsuarioDesdeTokenBody(body.Token)
	if err != nil {
		fmt.Println("entra token invalido")
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"status":  "Error",
			"message": err.Error(),
		})
	}

	user.PuntosGenero += body.Puntos
	if user.Point+body.Puntos < 0 {
		user.Point = 0
	} else {
		user.Point += body.Puntos
	}

	result := db.Model(&model.User{}).Where("id = ?", user.ID).Updates(map[string]interface{}{
		"puntos_genero": user.PuntosGenero,
		"point":         user.Point,
	})

	if result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al sumar los puntos",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "Succes",
		"message": "Puntos cargados correctamente",
	})

}

func SumarAnimePorPersonaje(c *fiber.Ctx) error {
	db := database.DB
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

	user, err := ObtenerUsuarioDesdeTokenBody(body.Token)
	if err != nil {
		fmt.Println("entra token invalido")
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"status":  "Error",
			"message": err.Error(),
		})
	}

	user.PuntosAnimePersonaje += body.Puntos

	if user.Point+body.Puntos < 0 {
		user.Point = 0
	} else {
		user.Point += body.Puntos
	}

	result := db.Model(&model.User{}).Where("id = ?", user.ID).Updates(map[string]interface{}{
		"puntos_anime_personaje": user.PuntosAnimePersonaje,
		"point":                  user.Point,
	})

	if result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al sumar los puntos",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "Succes",
		"message": "Puntos cargados correctamente",
	})

}

func SumarPasapalabras(c *fiber.Ctx) error {
	db := database.DB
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

	user, err := ObtenerUsuarioDesdeTokenBody(body.Token)
	if err != nil {
		fmt.Println("entra token invalido")
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"status":  "Error",
			"message": err.Error(),
		})
	}

	user.PuntosPasapalabra += body.Puntos

	if user.Point+body.Puntos < 0 {
		user.Point = 0
	} else {
		user.Point += body.Puntos
	}

	result := db.Model(&model.User{}).Where("id = ?", user.ID).Updates(map[string]interface{}{
		"puntos_pasapalabra": user.PuntosPasapalabra,
		"point":              user.Point,
	})

	if result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al sumar los puntos",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "Succes",
		"message": "Puntos cargados correctamente",
	})

}

func SumarPistas(c *fiber.Ctx) error {
	db := database.DB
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

	user, err := ObtenerUsuarioDesdeTokenBody(body.Token)
	if err != nil {
		fmt.Println("entra token invalido")
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"status":  "Error",
			"message": err.Error(),
		})
	}

	user.PuntosPistas += body.Puntos

	if user.Point+body.Puntos < 0 {
		user.Point = 0
	} else {
		user.Point += body.Puntos
	}

	result := db.Model(&model.User{}).Where("id = ?", user.ID).Updates(map[string]interface{}{
		"puntos_pistas": user.PuntosPistas,
		"point":         user.Point,
	})

	if result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al sumar los puntos",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "Succes",
		"message": "Puntos cargados correctamente",
	})

}

func SumarPersonajesDelAnime(c *fiber.Ctx) error {
	db := database.DB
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

	user, err := ObtenerUsuarioDesdeTokenBody(body.Token)
	if err != nil {
		fmt.Println("entra token invalido")
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"status":  "Error",
			"message": err.Error(),
		})
	}

	user.PuntosPersonajeAnime += body.Puntos

	if user.Point+body.Puntos < 0 {
		user.Point = 0
	} else {
		user.Point += body.Puntos
	}

	result := db.Model(&model.User{}).Where("id = ?", user.ID).Updates(map[string]interface{}{
		"puntos_personaje_anime": user.PuntosPersonajeAnime,
		"point":                  user.Point,
	})

	if result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al sumar los puntos",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "Succes",
		"message": "Puntos cargados correctamente",
	})

}

func SumarEscribeLosPersonajes(c *fiber.Ctx) error {
	db := database.DB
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

	user, err := ObtenerUsuarioDesdeTokenBody(body.Token)
	if err != nil {
		fmt.Println("entra token invalido")
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"status":  "Error",
			"message": err.Error(),
		})
	}

	user.PuntosEscribePersonajes += body.Puntos

	if user.Point+body.Puntos < 0 {
		user.Point = 0
	} else {
		user.Point += body.Puntos
	}

	result := db.Model(&model.User{}).Where("id = ?", user.ID).Updates(map[string]interface{}{
		"puntos_escribe_personajes": user.PuntosEscribePersonajes,
		"point":                     user.Point,
	})

	if result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al sumar los puntos",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "Succes",
		"message": "Puntos cargados correctamente",
	})

}

func SumarMemoryGame(c *fiber.Ctx) error {
	db := database.DB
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

	user, err := ObtenerUsuarioDesdeTokenBody(body.Token)
	if err != nil {
		fmt.Println("entra token invalido")
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"status":  "Error",
			"message": err.Error(),
		})
	}

	user.PuntosMemoryGame += body.Puntos

	if user.Point+body.Puntos < 0 {
		user.Point = 0
	} else {
		user.Point += body.Puntos
	}

	result := db.Model(&model.User{}).Where("id = ?", user.ID).Updates(map[string]interface{}{
		"puntos_memory_game": user.PuntosMemoryGame,
		"point":              user.Point,
	})

	if result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al sumar los puntos",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "Succes",
		"message": "Puntos cargados correctamente",
	})

}
