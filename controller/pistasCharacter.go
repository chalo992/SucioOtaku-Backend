package controller

import (
	"SO/database"
	"SO/model"
	"fmt"

	"github.com/gofiber/fiber/v2"
)

// POST /character/pistas
func CargarPistasCharacter(c *fiber.Ctx) error {
	db := database.DB
	var pistasCharacter []model.PistaCharacter

	// Agregar un log para depurar
	fmt.Println("Recibiendo pistas:", pistasCharacter)

	if err := c.BodyParser(&pistasCharacter); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "Faltan datos en el JSON",
		})
	}

	fmt.Println("Pistas después de BodyParser:", pistasCharacter)

	if err := db.Create(&pistasCharacter).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al guardar las pistas del personaje",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "Succes",
		"data":    pistasCharacter,
		"message": "Pistas guardadas con exito",
	})
}

func UpdatePistasCharacter(c *fiber.Ctx) error {
	db := database.DB
	var pistasUpdateCharacter model.UpdatePistasCharacter
	var character model.Character
	id := c.Params("id")

	// Parsear el body JSON
	if err := c.BodyParser(&pistasUpdateCharacter); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "Faltan datos en el JSON",
		})
	}

	fmt.Println("pistas", pistasUpdateCharacter.PistasCharacter)
	// Verificar que hay pistas para actualizar
	if len(pistasUpdateCharacter.PistasCharacter) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "No se recibieron pistas para actualizar",
		})
	}

	// Verificar que el personaje existe
	if err := db.First(&character, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"status":  "Error",
			"message": "No se encontró el personaje",
		})
	}

	// Eliminar pistas viejas
	if err := db.Where("character_id = ?", character.ID).Delete(&model.PistaCharacter{}).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al eliminar pistas anteriores",
		})
	}

	// Crear nuevas pistas
	var nuevasPistas []model.PistaCharacter
	for _, pista := range pistasUpdateCharacter.PistasCharacter {
		nuevasPistas = append(nuevasPistas, model.PistaCharacter{
			Pista:       pista,
			CharacterID: character.ID,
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
