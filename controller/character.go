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

// POST / character
func CreateCharacter(c *fiber.Ctx) error {
	db := database.DB
	character := new(model.Character)
	animeIDStr := c.FormValue("anime_id")

	animeID, err := strconv.ParseUint(animeIDStr, 10, 64)
	if err != nil || animeID == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "El campo anime_id es obligatorio y debe ser un número válido",
		})
	}

	if err := c.BodyParser(character); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "Faltan datos en el JSON",
		})
	}

	//Validar datos
	if character.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "El nombre es obligatorio",
		})
	}

	character.AnimeID = uint(animeID)
	var anime model.Anime
	if err := db.First(&anime, character.AnimeID).Error; err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "El anime especificado no existe",
		})
	}

	file1, err1 := c.FormFile("imagen1url")
	file2, err2 := c.FormFile("imagen2url")

	if err1 == nil && err2 == nil {
		// Ruta base donde se guardarán las imágenes
		baseDir := "./imagenes/imagenes_Personajes/"

		// Generar nombres únicos para las imágenes
		image1Name := fmt.Sprintf("%s_%s", time.Now().Format("20060102150405"), file1.Filename)
		image2Name := fmt.Sprintf("%s_%s", time.Now().Format("20060102150405"), file2.Filename)

		// Rutas completas para guardar las imágenes
		image1Path := fmt.Sprintf("%s%s", baseDir, image1Name)
		image2Path := fmt.Sprintf("%s%s", baseDir, image2Name)

		//Guardar la primera imagen
		if err := c.SaveFile(file1, image1Path); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status":  "Error",
				"message": "Error al guardar la imagen1",
			})
		}

		if err := c.SaveFile(file2, image2Path); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status":  "Error",
				"message": "Error al guardar la imagen2",
			})
		}

		// Guardar las rutas en el struct del anime
		character.Imagen1URL = image1Path
		character.Imagen2URL = image2Path
	}

	if err := db.Create(&character).Error; err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al cargar el personaje a la base de datos",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "Succes",
		"data":    character,
		"message": "Personaje cargado correctamente",
	})
}

// GET /character
// GET /character/:type
func GetCharacter(c *fiber.Ctx) error {
	db := database.DB
	categoryType := c.Params("type")

	if categoryType == "" {
		return GetAllCharacters(c, db)
	} else {
		return GetAllCharactercategoryType(c, db, categoryType)
	}
}

func GetAllCharacters(c *fiber.Ctx, db *gorm.DB) error {
	var characters []model.Character

	if err := db.Order("name ASC").Find(&characters).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al encontrar los personajes",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "succes",
		"data":    characters,
		"message": "Personajes encontrados correctamente",
	})
}

func GetAllCharactercategoryType(c *fiber.Ctx, db *gorm.DB, categoryType string) error {

	var characters []model.Character
	err := db.Joins("JOIN animes ON characters.anime_id = animes.id").
		Joins("JOIN anime_categories ON animes.id = anime_categories.anime_id").
		Joins("JOIN categories ON anime_categories.category_id = categories.id").
		Where("categories.type = ?", categoryType).
		Find(&characters).Error

	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"status":  "Error",
			"message": "Personajes no encontrados",
		})
	}

	// Si no hay personajes, retornar 404
	if len(characters) == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"status":  "Error",
			"message": "No se encontraron personajes para esta categoría",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "Succes",
		"data":    characters,
		"message": "Personajes encontrados correctamente",
	})
}

// GET /anime/:animeId
func GetCharactersAnime(c *fiber.Ctx) error {
	db := database.DB
	var personajes []model.Character
	animeid := c.Params("animeid")

	if err := db.Where("anime_id = ?", animeid).Find(&personajes).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al buscar los personajes del anime",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "succes",
		"data":    personajes,
		"message": "personajes encontrados correctamente",
	})
}

// GET /character/get/:id
func GetCharacterByID(c *fiber.Ctx) error {
	db := database.DB
	id := c.Params("id")
	var character model.Character

	if err := db.Preload("Pistas").First(&character, id).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al encontrar el personaje",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "Succes",
		"data":    character,
		"message": "Personaje encontrado correctamente",
	})
}

// GET /character/dificultad/:dificultad
func GetPersonajesDificultad(c *fiber.Ctx) error {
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

	var personajes []model.Character

	if err := db.Where("dificultad IN ?", []int{dif1, dif2}).Where("imagen1_url IS NOT NULL AND imagen1_url <> ''").
		Where("imagen2_url IS NOT NULL AND imagen2_url <> ''").Order("RANDOM()").Limit(200).Find(&personajes).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al obtener los personajes",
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
		"message": "Personajes encontrados correctamente",
	})
}

func GetPersonajesFacil(c *fiber.Ctx) error {
	db := database.DB
	var personajes []model.Character

	if err := db.Where("imagen1_url IS NOT NULL AND imagen1_url <> ''").
		Where("imagen2_url IS NOT NULL AND imagen2_url <> ''").Order("RANDOM()").Limit(200).Find(&personajes).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al obtener los personajes",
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
		"message": "Personajes encontrados correctamente",
	})
}

// DELETE/character/:id
func DeleteCharacter(c *fiber.Ctx) error {
	db := database.DB
	id := c.Params("id")
	var character model.Character

	// Iniciar transacción
	tx := db.Begin()

	// Buscar personaje dentro de la transacción
	if err := tx.First(&character, id).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"status":  "Error",
			"message": "Personaje no encontrado",
		})
	}

	// Eliminar pistas del personaje
	if err := tx.Where("character_id = ?", character.ID).Delete(&model.PistaCharacter{}).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al eliminar las pistas del personaje",
		})
	}

	// Eliminar personaje
	if err := tx.Delete(&character).Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al eliminar el personaje",
		})
	}

	// Confirmar la transacción
	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al confirmar la transacción",
		})
	}

	// Eliminar imágenes del personaje **fuera** de la transacción (solo si DB se borró bien)
	if !eliminarImagenesPersonaje(character) {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al borrar la/s imagen/es del personaje",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "Success",
		"message": "Personaje eliminado correctamente",
	})
}

func eliminarImagenPersonaje(imagePath string) bool {
	if err := os.Remove(imagePath); err != nil {
		fmt.Println(err)
		return true

	}
	return false
}

func eliminarImagenesPersonaje(character model.Character) bool {
	// Eliminar la primera imagen
	if eliminarImagenPersonaje(character.Imagen1URL) {
		return false
	}

	// Eliminar la segunda imagen
	if eliminarImagenPersonaje(character.Imagen2URL) {
		return false
	}

	return true
}

// PUT /character/:id
func UpdateCharacter(c *fiber.Ctx) error {
	db := database.DB
	id := c.Params("id")
	var character model.Character

	// Buscar personaje por ID
	if err := db.First(&character, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"status":  "Error",
			"message": "Personaje no encontrado",
		})
	}

	// Leer campos del formulario
	name := c.FormValue("name")
	apellido := c.FormValue("apellido")
	dificultad := c.FormValue("dificultad")
	descripcion1 := c.FormValue("descripcion1")
	descripcion2 := c.FormValue("descripcion2")

	dif, err := strconv.Atoi(dificultad)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "Dificultad no válida",
		})
	}

	// Asignar nuevos valores
	character.Name = name
	character.Apellido = apellido
	character.Dificultad = uint(dif)
	character.Descripcion1 = descripcion1
	character.Descripcion2 = descripcion2

	// Ruta base
	baseDir := "./imagenes/imagenes_Personajes/"

	// Imagen 1
	if file1, err := c.FormFile("imagen1url"); err == nil {
		_ = os.Remove(character.Imagen1URL) // eliminar vieja, ignorar error opcionalmente

		image1Name := fmt.Sprintf("%s_%s", time.Now().Format("20060102150405"), file1.Filename)
		image1Path := baseDir + image1Name

		if err := c.SaveFile(file1, image1Path); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status":  "Error",
				"message": "Error al guardar imagen1",
			})
		}
		character.Imagen1URL = image1Path
	}

	// Imagen 2
	if file2, err := c.FormFile("imagen2url"); err == nil {
		_ = os.Remove(character.Imagen2URL)

		image2Name := fmt.Sprintf("%s_%s", time.Now().Format("20060102150405"), file2.Filename)
		image2Path := baseDir + image2Name

		if err := c.SaveFile(file2, image2Path); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status":  "Error",
				"message": "Error al guardar imagen2",
			})
		}
		character.Imagen2URL = image2Path
	}

	// Guardar en la base de datos
	if err := db.Save(&character).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al actualizar el personaje",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "Success",
		"data":    character,
		"message": "Personaje actualizado correctamente",
	})
}

func modificarImagenesPersonajes(c *fiber.Ctx, character model.Character) (model.Character, error) {
	file1, err := c.FormFile("imagen1url")
	if err != nil {
		return character, err
	}

	file2, err := c.FormFile("imagen2url")
	if err != nil {
		return character, err
	}

	if !eliminarImagenesPersonaje(character) {
		return character, err
	}

	// Ruta base donde se guardarán las imágenes
	baseDir := "./imagenes/imagenes_Personajes/"

	// Generar nombres únicos para las imágenes
	image1Name := fmt.Sprintf("%s_%s", time.Now().Format("20060102150405"), file1.Filename)
	image2Name := fmt.Sprintf("%s_%s", time.Now().Format("20060102150405"), file2.Filename)

	// Rutas completas para guardar las imágenes
	image1Path := fmt.Sprintf("%s%s", baseDir, image1Name)
	image2Path := fmt.Sprintf("%s%s", baseDir, image2Name)

	// Guardar la primera imagen
	if err := c.SaveFile(file1, image1Path); err != nil {
		return character, err
	}

	// Guardar la segunda imagen
	if err := c.SaveFile(file2, image2Path); err != nil {
		return character, err
	}

	// Guardar las rutas en el struct del anime
	character.Imagen1URL = image1Path
	character.Imagen2URL = image2Path

	return character, nil
}
