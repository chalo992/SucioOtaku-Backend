package controller

import (
	"SO/database"
	"SO/model"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// POST /category
func CreateCategory(c *fiber.Ctx) error {
	db := database.DB
	category := new(model.Category)
	if err := c.BodyParser(category); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "Faltan datos en el JSON",
		})
	}

	var categoriaRegistrada model.Category
	if err := db.Where("type = ?", category.Type).First(&categoriaRegistrada).Error; err == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Categoria ya registrada",
		})
	}

	if err := db.Create(&category).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al crear la categoria",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "Success",
		"data":    category,
		"message": "Categoria creada correctamente",
	})
}

// GET /category
// GET /category/:id
func GetCategory(c *fiber.Ctx) error {
	db := database.DB
	id := c.Params("id")

	if id == "" {
		return getCategorys(c, db)
	} else {
		return getCategoryById(c, db, id)
	}
}

func getCategorys(c *fiber.Ctx, db *gorm.DB) error {

	var categorys []model.Category

	if err := db.Order("type ASC").Find(&categorys).Error; err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al encontrar las categorias",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "succes",
		"data":    categorys,
		"message": "Categorias encontradas",
	})
}

func getCategoryById(c *fiber.Ctx, db *gorm.DB, id string) error {

	var category model.Category

	if err := db.First(&category, id).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"satus":   "Error",
			"message": "Error al encontrar la categoria",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "succes",
		"data":    category,
		"message": "Categoria encontrada",
	})
}

// GET /anime/category
func GetAnimeCategory(c *fiber.Ctx) error {
	db := database.DB
	anime_id := c.Params("id")
	var categorias []model.Category

	// Usamos Joins para obtener solo las categorías asociadas al AnimeID
	if err := db.Joins("JOIN anime_categories ON anime_categories.category_id = categories.id").
		Where("anime_categories.anime_id = ?", anime_id).
		Find(&categorias).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al encontrar las categorias del anime",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "succes",
		"data":    categorias,
		"message": "Categorias encontradas correctamente",
	})
}

// PUT /category/:id
func UpdateCategory(c *fiber.Ctx) error {
	db := database.DB
	categoryUpdate := new(model.Category)
	var category model.Category

	id := c.Params("id")

	if err := c.BodyParser(categoryUpdate); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Faltan datos en el JSON",
		})
	}

	if err := db.First(&category, id).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "No se encontró la categoria",
		})
	}

	category.Type = categoryUpdate.Type

	if err := db.Save(&category).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al actualizar la categoria",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "succes",
		"data":    category,
		"message": "Categoria actualizada correctamente",
	})

}

// DELETE / category / :id
func DeleteCategory(c *fiber.Ctx) error {
	db := database.DB
	id := c.Params("id")
	var category model.Category

	if err := db.First(&category, id).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Categoria no encontrada",
		})
	}

	if err := db.Model(&category).Association("Animes").Clear(); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al eliminar la categoria asociada a los animes",
		})
	}

	if err := db.Delete(&category, id).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al borrar la categoria",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "succes",
		"message": "Categoria eliminada correctamente",
	})
}
