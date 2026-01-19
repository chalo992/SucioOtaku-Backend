package controller

import (
	"SO/database"
	"SO/model"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// POST /anime
func CreateAnime(c *fiber.Ctx) error {
	db := database.DB
	anime := new(model.Anime)
	var categories []model.Category

	if err := c.BodyParser(anime); err != nil {
		fmt.Println("entra 1")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "Faltan datos en el JSON",
		})
	}

	// Validar datos obligatorios
	if anime.NameJapon == "" || anime.NameIngles == "" || anime.NameLatino == "" {
		fmt.Println("entra 2")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "Los nombres son obligatorios",
		})
	}

	existingAnime := new(model.Anime)
	if err := db.Where("name_japon = ?", anime.NameJapon).First(&existingAnime).Error; err == nil {
		fmt.Println("entra 3")
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{
			"status":  "Error",
			"message": "Anime ya registrado",
		})
	}

	// Obtener archivos de imagen
	file1, err1 := c.FormFile("imagen1url")
	file2, err2 := c.FormFile("imagen2url")

	if err1 == nil && err2 == nil {
		// Ruta base local donde se guardarán las imágenes (servidor)
		baseDir := "./imagenes/imagenes_Animes/"

		// Generar nombres únicos para las imágenes
		timestamp := time.Now().Format("20060102150405")
		image1Name := fmt.Sprintf("%s_%s", timestamp, file1.Filename)
		image2Name := fmt.Sprintf("%s_%s", timestamp, file2.Filename)

		// Rutas completas para guardar en disco
		image1Path := baseDir + image1Name
		image2Path := baseDir + image2Name

		// Guardar las imágenes en el servidor
		if err := c.SaveFile(file1, image1Path); err != nil {
			fmt.Println("entra 6")
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status":  "Error",
				"message": "Error al guardar la imagen1",
			})
		}

		if err := c.SaveFile(file2, image2Path); err != nil {
			fmt.Println("entra 7")
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status":  "Error",
				"message": "Error al guardar la imagen2",
			})
		}

		// Guardar rutas relativas para que el frontend arme la URL
		anime.Imagen1URL = "/imagenes/imagenes_Animes/" + image1Name
		anime.Imagen2URL = "/imagenes/imagenes_Animes/" + image2Name
	}

	// Procesar categorías si vienen en el formulario
	categoriesForm := strings.TrimSpace(c.FormValue("categories"))
	if categoriesForm != "" {
		categoryNames := strings.Split(categoriesForm, ",")
		for _, name := range categoryNames {
			trimmedName := strings.TrimSpace(name)
			var category model.Category
			if err := db.Where("type = ?", trimmedName).First(&category).Error; err != nil {
				fmt.Println("entra 8")
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
					"status":  "Error",
					"message": fmt.Sprintf("Categoría '%s' no encontrada", trimmedName),
				})
			}
			categories = append(categories, category)
		}
	}

	// Guardar anime en la base
	if err := db.Create(&anime).Error; err != nil {
		fmt.Println("entra 9")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al cargar el anime a la base de datos",
		})
	}

	// Asociar categorías si hay
	if categoriesForm != "" {
		for _, category := range categories {
			if err := db.Model(&anime).Association("Categories").Append(&category); err != nil {
				fmt.Println("entra 10")
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"status":  "Error",
					"message": "Error al asociar las categorías al anime",
				})
			}
		}
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "Success",
		"data":    anime,
		"message": "Anime cargado correctamente",
	})
}

// GET /anime
// GET /anime/:type
func GetAnime(c *fiber.Ctx) error {
	db := database.DB
	categoryType := c.Params("type")

	if categoryType == "" {
		return GetAllAnimes(c, db)
	} else if _, err := strconv.Atoi(categoryType); err == nil {
		return GetAnimeById(c, categoryType, db)
	} else {
		return GetAllAnimeCategoryID(c, db, categoryType)
	}
}

func GetAllAnimes(c *fiber.Ctx, db *gorm.DB) error {
	var animes []model.Anime
	if err := db.Order("name_japon ASC").Preload("Categories").Find(&animes).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al encontrar los animes",
		})
	}

	baseURL := os.Getenv("BASE_URL")
	for i := range animes {
		// Asegúrate de que la imagen URL comience con /
		if !strings.HasPrefix(animes[i].Imagen1URL, "/") {
			animes[i].Imagen1URL = "/" + animes[i].Imagen1URL
		}
		if !strings.HasPrefix(animes[i].Imagen2URL, "/") {
			animes[i].Imagen2URL = "/" + animes[i].Imagen2URL
		}

		animes[i].Imagen1URL = baseURL + animes[i].Imagen1URL
		animes[i].Imagen2URL = baseURL + animes[i].Imagen2URL
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"status": "success", "data": animes, "message": "Animes encontrados"})
}

func GetAllAnimeCategoryID(c *fiber.Ctx, db *gorm.DB, categoryType string) error {
	var category model.Category
	if err := db.Where("type = ?", categoryType).Preload("Animes").First(&category).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"status":  "Error",
			"message": "Categoría no encontrada",
		})
	}

	// Obtener el slice de animes asociados
	animes := category.Animes

	// Retornar los animes como respuesta
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "Success",
		"data":    animes,
		"message": "Animes obtenidos correctamente",
	})
}

// GET /anime/:id
func GetAnimeById(c *fiber.Ctx, id string, db *gorm.DB) error {
	var anime model.Anime
	if err := db.Preload("Categories").Preload("Pistas").First(&anime, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"status":  "Error",
			"message": "Anime no encontrado",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "succes",
		"data":    anime,
		"message": "Anime obtenido correctamente",
	})
}

// GET /anime/dificultad/:dificultad
func GetAnimeDificultad(c *fiber.Ctx) error {
	db := database.DB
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

	var animes []model.Anime

	if err := db.Where("dificultad IN ?", []int{dif1, dif2}).Where("imagen1_url IS NOT NULL AND imagen1_url <> ''").
		Where("imagen2_url IS NOT NULL AND imagen2_url <> ''").Order("RANDOM()").Limit(200).Find(&animes).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al obtener los animes",
		})
	}

	baseURL := os.Getenv("BASE_URL")
	for i := range animes {
		// Asegúrate de que la imagen URL comience con /
		if !strings.HasPrefix(animes[i].Imagen1URL, "/") {
			animes[i].Imagen1URL = "/" + animes[i].Imagen1URL
		}
		if !strings.HasPrefix(animes[i].Imagen2URL, "/") {
			animes[i].Imagen2URL = "/" + animes[i].Imagen2URL
		}

		animes[i].Imagen1URL = baseURL + animes[i].Imagen1URL
		animes[i].Imagen2URL = baseURL + animes[i].Imagen2URL
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "Succes",
		"data":    animes,
		"message": "Animes encontrados correctamente",
	})

}

// GET /anime/dificultad/facil
func GetAnimeDificultadFacil(c *fiber.Ctx) error {
	db := database.DB
	var animes []model.Anime

	if err := db.Where("imagen1_url IS NOT NULL AND imagen1_url <> ''").
		Where("imagen2_url IS NOT NULL AND imagen2_url <> ''").Order("RANDOM()").Limit(200).Find(&animes).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al obtener los animes",
		})
	}

	baseURL := os.Getenv("BASE_URL")
	for i := range animes {
		// Asegúrate de que la imagen URL comience con /
		if !strings.HasPrefix(animes[i].Imagen1URL, "/") {
			animes[i].Imagen1URL = "/" + animes[i].Imagen1URL
		}
		if !strings.HasPrefix(animes[i].Imagen2URL, "/") {
			animes[i].Imagen2URL = "/" + animes[i].Imagen2URL
		}

		animes[i].Imagen1URL = baseURL + animes[i].Imagen1URL
		animes[i].Imagen2URL = baseURL + animes[i].Imagen2URL
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "Succes",
		"data":    animes,
		"message": "Animes encontrados correctamente",
	})

}

// GET /anime/animeporgenero
func GetAnimePorGenero(c *fiber.Ctx) error {
	db := database.DB
	var categorias []model.Category
	var animeGeneros []model.AnimeGenero

	// Paso 1: Obtener categorías aleatorias
	err := db.
		Table("categories").
		Select("categories.*").
		Joins("JOIN anime_categories ON anime_categories.category_id = categories.id").
		Group("categories.id").
		Having("COUNT(anime_categories.anime_id) >= ?", 3).
		Order("RANDOM()").
		Limit(3).
		Find(&categorias).Error

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al obtener los géneros con al menos 3 animes",
		})
	}

	baseURL := os.Getenv("BASE_URL")

	// Obtener animes por categoría
	for _, category := range categorias {
		var animes []model.Anime

		// Obtener los animes que pertenecen a la categoría actual
		err := db.Model(&category).Association("Animes").Find(&animes)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status":  "Error",
				"message": "Error el anime",
			})
		}

		// Ajustar las URLs de las imágenes
		for i := range animes {
			if !strings.HasPrefix(animes[i].Imagen1URL, "/") {
				animes[i].Imagen1URL = "/" + animes[i].Imagen1URL
			}
			if !strings.HasPrefix(animes[i].Imagen2URL, "/") {
				animes[i].Imagen2URL = "/" + animes[i].Imagen2URL
			}

			animes[i].Imagen1URL = baseURL + animes[i].Imagen1URL
			animes[i].Imagen2URL = baseURL + animes[i].Imagen2URL
		}

		animeGeneros = append(animeGeneros, model.AnimeGenero{
			Categoria: category.Type,
			Animes:    animes,
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "Success",
		"data":    animeGeneros,
		"message": "Animes encontrados con sus respectivos géneros",
	})
}

// PUT /anime/:id
func UpdateAnime(c *fiber.Ctx) error {
	db := database.DB
	id := c.Params("id")
	var anime model.Anime

	if err := db.First(&anime, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"status":  "Error",
			"message": "Anime no encontrado",
		})
	}

	// Leer campos del formulario
	nameLatino := c.FormValue("nameLatino")
	nameIngles := c.FormValue("nameIngles")
	nameJapon := c.FormValue("nameJapon")
	dificultad := c.FormValue("dificultad")

	dif, err := strconv.Atoi(dificultad)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"status":  "Error",
			"message": "Dificultad no valida",
		})
	}
	descripcion1 := c.FormValue("descripcion1")
	descripcion2 := c.FormValue("descripcion2")
	categoryIDsForm := c.FormValue("categories")

	// Actualizar datos básicos
	anime.NameLatino = nameLatino
	anime.NameIngles = nameIngles
	anime.NameJapon = nameJapon
	anime.Dificultad = uint(dif)
	anime.Descripcion1 = descripcion1
	anime.Descripcion2 = descripcion2

	// Defino baseDir una sola vez
	baseDir := "./imagenes/imagenes_Animes/"

	// Imagen 1
	file1, err1 := c.FormFile("imagen1url")
	if err1 == nil {
		// Elimino la imagen anterior (ignoro error)
		_ = os.Remove(anime.Imagen1URL)

		// Genero nombre y ruta nueva
		image1Name := fmt.Sprintf("%s_%s", time.Now().Format("20060102150405"), file1.Filename)
		image1Path := baseDir + image1Name

		// Guardo archivo nuevo
		if err := c.SaveFile(file1, image1Path); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status":  "Error",
				"message": "Error guardando imagen1",
			})
		}
		anime.Imagen1URL = image1Path
	}

	// Imagen 2
	file2, err2 := c.FormFile("imagen2url")
	if err2 == nil {
		// Elimino imagen anterior (ignoro error)
		_ = os.Remove(anime.Imagen2URL)

		// Genero nombre y ruta nueva
		image2Name := fmt.Sprintf("%s_%s", time.Now().Format("20060102150405"), file2.Filename)
		image2Path := baseDir + image2Name

		// Guardo archivo nuevo
		if err := c.SaveFile(file2, image2Path); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status":  "Error",
				"message": "Error guardando imagen2",
			})
		}
		anime.Imagen2URL = image2Path
	}

	// Procesar categorías igual que antes (parsear categoryIDsForm y actualizar asociaciones)
	if categoryIDsForm != "" {
		var categories []model.Category
		categoryIDs := strings.Split(categoryIDsForm, ",")
		for _, idStr := range categoryIDs {
			var category model.Category
			var id uint

			idStr = strings.TrimSpace(idStr)
			if _, err := fmt.Sscan(idStr, &id); err != nil {
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
					"status":  "Error",
					"message": "ID de categoría inválido: " + idStr,
				})
			}

			if err := db.First(&category, id).Error; err != nil {
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
					"status":  "Error",
					"message": fmt.Sprintf("Categoría con ID %d no encontrada", id),
				})
			}
			categories = append(categories, category)
		}

		if err := db.Model(&anime).Association("Categories").Clear(); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status":  "Error",
				"message": "Error al eliminar las categorías existentes",
			})
		}

		for _, category := range categories {
			if err := db.Model(&anime).Association("Categories").Append(&category); err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"status":  "Error",
					"message": "Error al asociar las categorías al anime",
				})
			}
		}
	}

	// Guardar cambios
	if err := db.Save(&anime).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al actualizar el anime en la base de datos",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "Success",
		"data":    anime,
		"message": "Anime actualizado correctamente",
	})
}

/*
func modificarImagenes(c *fiber.Ctx, anime model.Anime) (model.Anime, error) {
	file1, err := c.FormFile("imagen1url")
	if err != nil {
		return anime, err
	}

	file2, err := c.FormFile("imagen2url")
	if err != nil {
		return anime, err
	}

	if !eliminarImagenesAnime(anime) {
		return anime, err
	}

	// Ruta base donde se guardarán las imágenes
	baseDir := "./imagenes/imagenes_Animes/"

	// Generar nombres únicos para las imágenes
	image1Name := fmt.Sprintf("%s_%s", time.Now().Format("20060102150405"), file1.Filename)
	image2Name := fmt.Sprintf("%s_%s", time.Now().Format("20060102150405"), file2.Filename)

	// Rutas completas para guardar las imágenes
	image1Path := fmt.Sprintf("%s%s", baseDir, image1Name)
	image2Path := fmt.Sprintf("%s%s", baseDir, image2Name)

	// Guardar la primera imagen
	if err := c.SaveFile(file1, image1Path); err != nil {
		return anime, err
	}

	// Guardar la segunda imagen
	if err := c.SaveFile(file2, image2Path); err != nil {
		return anime, err
	}

	anime.Imagen1URL = image1Path
	anime.Imagen2URL = image2Path

	return anime, nil

}
*/

func eliminarImagen(imagePath string) bool {
	if err := os.Remove(imagePath); err != nil {
		fmt.Println("Error al eliminar imagen:", err)
		return false // ❌ Falló al eliminar
	}
	return true // ✅ Imagen eliminada con éxito
}

func eliminarImagenesAnime(anime model.Anime) bool {
	if !eliminarImagen(anime.Imagen1URL) {
		return false
	}
	if !eliminarImagen(anime.Imagen2URL) {
		return false
	}
	return true
}

// getCharacterIDs extrae los IDs de los personajes
func getCharacterIDs(characters []model.Character) []uint {
	ids := make([]uint, len(characters))
	for i, character := range characters {
		ids[i] = character.ID
	}
	return ids
}

// DELETE /anime/:id
func DeleteAnime(c *fiber.Ctx) error {
	db := database.DB
	id := c.Params("id")
	fmt.Println(id)

	var anime model.Anime
	var characters []model.Character

	// Iniciar transacción
	tx := db.Begin()

	// Buscar el anime
	if err := tx.First(&anime, id).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"status":  "Error",
			"message": "Anime no encontrado",
		})
	}

	// Eliminar categorías asociadas
	if err := tx.Model(&anime).Association("Categories").Clear(); err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al eliminar las categorías asociadas",
		})
	}

	// Eliminar pistas del anime
	if err := tx.Where("anime_pista = ?", anime.ID).Delete(&model.PistaAnime{}).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al eliminar las pistas del anime",
		})
	}

	// Obtener personajes asociados
	if err := tx.Where("anime_id = ?", anime.ID).Find(&characters).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al obtener personajes",
		})
	}

	// Eliminar pistas de personajes (si hay constraints que lo requieran)
	if err := tx.Where("character_id IN (?)", getCharacterIDs(characters)).Delete(&model.PistaCharacter{}).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al eliminar pistas de personajes",
		})
	}

	// Eliminar personajes
	if err := tx.Where("anime_id = ?", anime.ID).Delete(&model.Character{}).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al eliminar personajes",
		})
	}

	// Eliminar el anime
	if err := tx.Delete(&anime).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al eliminar el anime",
		})
	}

	// Confirmar transacción antes de eliminar archivos
	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al confirmar la transacción",
		})
	}

	// ✅ Ahora sí: eliminar imágenes del sistema de archivos
	for _, character := range characters {
		eliminarImagenesPersonajeAnime(character)
	}
	eliminarImagenesAnime(anime)

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "Success",
		"message": "Anime eliminado correctamente",
	})
}

func eliminarImagenPersonajeAnime(imagePath string) bool {
	if err := os.Remove(imagePath); err != nil {
		fmt.Println(err)
		return true

	}
	return false
}

func eliminarImagenesPersonajeAnime(character model.Character) bool {
	// Eliminar la primera imagen
	if eliminarImagenPersonajeAnime(character.Imagen1URL) {
		return false
	}

	// Eliminar la segunda imagen
	if eliminarImagenPersonajeAnime(character.Imagen2URL) {
		return false
	}

	return true
}
