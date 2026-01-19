package controller

import (
	"SO/database"
	"SO/model"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// GET /por/personaje
func GetAnimePorPersonaje(c *fiber.Ctx) error {
	db := database.DB
	var personajes []model.Character
	dificultad1 := c.Params("dificultad1")
	dificultad2 := c.Params("dificultad2")
	dif1, err1 := strconv.Atoi(dificultad1)
	dif2, err2 := strconv.Atoi(dificultad2)

	if err1 != nil || err2 != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Dificultad no valida",
		})
	}

	if err := db.Where("imagen1_url IS NOT NULL AND imagen1_url <> ''").
		Where("imagen2_url IS NOT NULL AND imagen2_url <> ''").Preload("Anime").Where("dificultad IN ?", []int{dif1, dif2}).Order("RANDOM()").Limit(200).Find(&personajes).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al obtener los animes",
		})
	}

	baseURL := os.Getenv("BASE_URL")
	for i := range personajes {
		// Asegúrate de que la imagen URL comience con /
		if !strings.HasPrefix(personajes[i].Imagen1URL, "/") {
			personajes[i].Imagen1URL = "/" + personajes[i].Imagen1URL
		}
		if !strings.HasPrefix(personajes[i].Imagen2URL, "/") {
			personajes[i].Imagen2URL = "/" + personajes[i].Imagen2URL
		}

		personajes[i].Imagen1URL = baseURL + personajes[i].Imagen1URL
		personajes[i].Imagen2URL = baseURL + personajes[i].Imagen2URL
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "Succes",
		"data":    personajes,
		"message": "Personajes encontrados con sus respectivos animes",
	})

}

func GetAnimePorPersonajeFacil(c *fiber.Ctx) error {
	db := database.DB
	var personajes []model.Character

	if err := db.Where("imagen1_url IS NOT NULL AND imagen1_url <> ''").
		Where("imagen2_url IS NOT NULL AND imagen2_url <> ''").Preload("Anime").Order("RANDOM()").Limit(200).Find(&personajes).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al obtener los animes",
		})
	}

	baseURL := os.Getenv("BASE_URL")
	for i := range personajes {
		// Asegúrate de que la imagen URL comience con /
		if !strings.HasPrefix(personajes[i].Imagen1URL, "/") {
			personajes[i].Imagen1URL = "/" + personajes[i].Imagen1URL
		}
		if !strings.HasPrefix(personajes[i].Imagen2URL, "/") {
			personajes[i].Imagen2URL = "/" + personajes[i].Imagen2URL
		}

		personajes[i].Imagen1URL = baseURL + personajes[i].Imagen1URL
		personajes[i].Imagen2URL = baseURL + personajes[i].Imagen2URL
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "Succes",
		"data":    personajes,
		"message": "Personajes encontrados con sus respectivos animes",
	})

}

// GET /juego/pasapalabra
func GetPasapalabra(c *fiber.Ctx) error {
	db := database.DB
	var characters []model.Character
	var animes []model.Anime
	var pasapalabra model.Pasapalabra

	if err := db.Where("descripcion1 IS NOT NULL AND descripcion1 <> ''").
		Where("descripcion2 IS NOT NULL AND descripcion2 <> ''").Find(&characters).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al buscar los perosnajes",
		})
	}

	if err := db.Where("descripcion1 IS NOT NULL AND descripcion1 <> ''").
		Where("descripcion2 IS NOT NULL AND descripcion2 <> ''").Find(&animes).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al buscar los animes",
		})
	}

	pasapalabra.Personajes = characters
	pasapalabra.Animes = animes

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "Succes",
		"data":    pasapalabra,
		"message": "Animes y personajes encontrados exitosamente",
	})

}

func MemoriaJuego(c *fiber.Ctx) error {

	db := database.DB
	var memoryGame model.MemoryGame
	baseURL := os.Getenv("BASE_URL")

	for i := 1; i <= 5; i++ {
		var animeIDs []uint
		if err := db.Model(&model.Character{}).Select("anime_id").Group("anime_id").
			Having("COUNT(*) >= ?", 3).Order("RANDOM()").Limit(1+i).
			Pluck("anime_id", &animeIDs).Error; err != nil {
			return c.Status(fiber.StatusOK).JSON(fiber.Map{
				"status":  "Error",
				"message": "No se encontraron animes para el juego",
			})
		}

		var personajes []model.Character
		for _, id := range animeIDs {
			var subset []model.Character
			if err := db.Where("anime_id = ?", id).Order("RANDOM()").Limit(3).Find(&subset).Error; err != nil {
				return c.Status(fiber.StatusOK).JSON(fiber.Map{
					"status":  "Error",
					"message": "No se encontraron personajes para el juego",
				})
			}
			personajes = append(personajes, subset...)
		}

		rand.Shuffle(len(personajes), func(i, j int) {
			personajes[i], personajes[j] = personajes[j], personajes[i]
		})

		for i := range personajes {
			// Asegúrate de que la imagen URL comience con /
			if !strings.HasPrefix(personajes[i].Imagen1URL, "/") {
				personajes[i].Imagen1URL = "/" + personajes[i].Imagen1URL
			}
			if !strings.HasPrefix(personajes[i].Imagen2URL, "/") {
				personajes[i].Imagen2URL = "/" + personajes[i].Imagen2URL
			}

			personajes[i].Imagen1URL = baseURL + personajes[i].Imagen1URL
			personajes[i].Imagen2URL = baseURL + personajes[i].Imagen2URL
		}

		switch i {
		case 1:
			memoryGame.Ronda1 = personajes
		case 2:
			memoryGame.Ronda2 = personajes
		case 3:
			memoryGame.Ronda3 = personajes
		case 4:
			memoryGame.Ronda4 = personajes
		case 5:
			memoryGame.Ronda5 = personajes
		}
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "Succes",
		"data":    memoryGame,
		"message": "Personajes encontrados exitosamente",
	})

}
