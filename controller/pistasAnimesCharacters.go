package controller

import (
	"SO/database"
	"SO/model"
	"os"

	"math/rand"
	"time"

	"github.com/gofiber/fiber/v2"
)

func GetAnimeORAcharacterPistas(c *fiber.Ctx) error {
	db := database.DB
	var personaje model.Character
	//var anime model.Anime

	rand.Seed(time.Now().UnixNano())
	num := rand.Intn(2) + 1
	baseURL := os.Getenv("BASE_URL")

	if num == 1 {
		// Personaje con pistas
		if err := db.Preload("Pistas", "pista <> ''").
			Joins("JOIN pista_characters ON pista_characters.character_id = characters.id").
			Group("characters.id").
			Order("RANDOM()").
			Limit(1).
			Find(&personaje).Error; err != nil || personaje.ID == 0 {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"status":  "Error",
				"message": "No se encontró un personaje con pistas",
			})
		}

		personaje.Imagen1URL = baseURL + "/" + personaje.Imagen1URL
		personaje.Imagen2URL = baseURL + "/" + personaje.Imagen2URL

		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"status":  "Success",
			"data":    personaje,
			"message": "Personaje con pistas encontrado",
		})

	} else {
		// Anime con pistas
		var animes []model.Anime

		// Subquery para solo animes con pistas no vacías
		subQuery := db.Model(&model.PistaAnime{}).
			Select("anime_pista").
			Where("pista <> ''")

		if err := db.Preload("Pistas", "pista <> ''").
			Where("id IN (?)", subQuery).
			Order("RANDOM()").
			Limit(1).
			Find(&animes).Error; err != nil || len(animes) == 0 {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"status":  "Error",
				"message": "No se encontró un anime con pistas válidas",
			})
		}

		anime := animes[0]
		anime.Imagen1URL = baseURL + "/" + anime.Imagen1URL
		anime.Imagen2URL = baseURL + "/" + anime.Imagen2URL

		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"status":  "Success",
			"data":    anime,
			"message": "Anime con pistas encontrado",
		})
	}
}
