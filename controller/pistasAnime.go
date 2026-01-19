package controller

import (
	"SO/database"
	"SO/model"

	"github.com/gofiber/fiber/v2"
)

// POST /anime/pistas
func CargarPistas(c *fiber.Ctx) error {
	db := database.DB
	var pistasAnime model.Pistas
	var anime model.Anime
	id := c.Params("id")

	if err := c.BodyParser(&pistasAnime); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "Faltan datos en el JSON",
		})
	}

	if err := db.First(&anime, id).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al buscar el anime",
		})
	}

	for i := range pistasAnime.PistasAnime {
		pistasAnime.PistasAnime[i].AnimePista = anime.ID
	}

	if err := db.Create(&pistasAnime.PistasAnime).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al guardar las pistas",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "Succes",
		"data":    pistasAnime.PistasAnime,
		"message": "Pistas guardadas con exito",
	})
}

func UpdatePistas(c *fiber.Ctx) error {
	db := database.DB
	var pistasUpdate model.UpdatePistas
	var anime model.Anime
	id := c.Params("id")

	// Parsear el body JSON
	if err := c.BodyParser(&pistasUpdate); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "Faltan datos en el JSON",
		})
	}

	// Verificar que hay pistas para actualizar
	if len(pistasUpdate.PistasAnime) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "No se recibieron pistas para actualizar",
		})
	}

	// Verificar que el anime existe
	if err := db.First(&anime, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"status":  "Error",
			"message": "No se encontró el anime",
		})
	}

	// Eliminar pistas viejas
	if err := db.Where("anime_pista = ?", anime.ID).Delete(&model.PistaAnime{}).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al eliminar pistas anteriores",
		})
	}

	// Crear nuevas pistas
	var nuevasPistas []model.PistaAnime
	for _, pista := range pistasUpdate.PistasAnime {
		nuevasPistas = append(nuevasPistas, model.PistaAnime{
			Pista:      pista,
			AnimePista: anime.ID,
		})
	}

	// Guardar las nuevas pistas
	if err := db.Create(&nuevasPistas).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al guardar las nuevas pistas",
		})
	}

	// Respuesta exitosa
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "Success",
		"data":    nuevasPistas,
		"message": "Pistas actualizadas con éxito",
	})
}
