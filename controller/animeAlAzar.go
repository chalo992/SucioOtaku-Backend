package controller

import (
	"SO/database"
	"SO/model"

	"os"
	"strings"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// PUT /anime/habilitar
func HabilitarEscribirPersonajes(c *fiber.Ctx) error {
	db := database.DB
	id := c.Params("id")
	var anime model.Anime

	if err := db.First(&anime, id).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Anime no encontrado",
		})
	}

	anime.EscribirPersonajes = !anime.EscribirPersonajes

	if err := db.Save(&anime).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al guardar los cambios",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "Succes",
		"message": "Se cambio el estado del anime",
	})
}

// GET /anime/alazar
func GetAnimeAlAzar(c *fiber.Ctx) error {
	db := database.DB
	var anime model.Anime
	var characters []model.Character

	if err := db.Where("escribir_personajes = ?", true).Preload("Characters").Order("RANDOM()").Find(&anime).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al encontrar un anime con sus personajes al azar",
		})
	}

	baseURL := os.Getenv("BASE_URL")
	anime.Imagen1URL = baseURL + "/" + anime.Imagen1URL
	anime.Imagen2URL = baseURL + "/" + anime.Imagen2URL

	for i := range anime.Characters {
		// Asegúrate de que la imagen URL comience con /
		if !strings.HasPrefix(anime.Characters[i].Imagen1URL, "/") {
			anime.Characters[i].Imagen1URL = "/" + anime.Characters[i].Imagen1URL
		}
		if !strings.HasPrefix(anime.Characters[i].Imagen2URL, "/") {
			anime.Characters[i].Imagen2URL = "/" + anime.Characters[i].Imagen2URL
		}

		anime.Characters[i].Imagen1URL = baseURL + anime.Characters[i].Imagen1URL
		anime.Characters[i].Imagen2URL = baseURL + anime.Characters[i].Imagen2URL
	}

	if err := db.Find(&characters).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al encontrar los personajes",
		})
	}

	characters = eliminarPersonajes(anime.Characters, characters)

	for i := range characters {
		characters[i].Imagen1URL = baseURL + "/" + characters[i].Imagen1URL
		characters[i].Imagen2URL = baseURL + "/" + characters[i].Imagen2URL
	}

	var animePersonaje model.AnimeYPersonajes

	animePersonaje.Anime = anime
	animePersonaje.Personajes = characters

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "success",
		"data":    animePersonaje,
		"message": "Anime con sus personajes al azar encontrado correctamente",
	})
}

// eliminarPersonajes devuelve un nuevo slice con los personajes que no pertenecen al anime
func eliminarPersonajes(animePersonajes []model.Character, personajes []model.Character) []model.Character {
	var resultado []model.Character
	for _, p := range personajes {
		if !contiene(animePersonajes, p) {
			resultado = append(resultado, p)
		}
	}
	return resultado
}

// contiene verifica si un personaje ya está en la lista (comparando por ID)
func contiene(personajes []model.Character, objetivo model.Character) bool {
	for _, p := range personajes {
		if p.ID == objetivo.ID {
			return true
		}
	}
	return false
}

// GET /anime/alazar/imagen
func GetAnimeAlAzarImgagen(c *fiber.Ctx) error {
	db := database.DB
	var todos model.TodosAnimeYPersonajesImagen

	const cantidadNecesaria = 5
	const minimoPersonajesConImagen = 3

	baseURL := os.Getenv("BASE_URL")

	// 1️⃣ Traer animes que tengan al menos 3 personajes con imágenes
	var candidatos []model.Anime
	subQuery := db.Model(&model.Character{}).
		Select("anime_id").
		Where("imagen1_url IS NOT NULL AND imagen1_url <> ''").
		Where("imagen2_url IS NOT NULL AND imagen2_url <> ''").
		Group("anime_id").
		Having("COUNT(id) >= ?", minimoPersonajesConImagen)

	if err := db.Preload("Characters", func(db *gorm.DB) *gorm.DB {
		return db.Where("imagen1_url IS NOT NULL AND imagen1_url <> ''").
			Where("imagen2_url IS NOT NULL AND imagen2_url <> ''")
	}).
		Where("id IN (?)", subQuery).
		Order("RANDOM()").
		Limit(cantidadNecesaria).
		Find(&candidatos).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al encontrar animes al azar",
		})
	}

	if len(candidatos) == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"status":  "Error",
			"message": "No se encontraron animes con al menos 3 personajes con imágenes",
		})
	}

	// 2️⃣ Traer todos los personajes con imágenes que no pertenezcan a los animes seleccionados
	var personajesExtras []model.Character
	var animeIDs []uint
	for _, a := range candidatos {
		animeIDs = append(animeIDs, a.ID)
	}

	if err := db.Where("imagen1_url IS NOT NULL AND imagen1_url <> ''").
		Where("imagen2_url IS NOT NULL AND imagen2_url <> ''").
		Where("anime_id NOT IN ?", animeIDs).
		Find(&personajesExtras).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al traer personajes extra",
		})
	}

	// Agregar baseURL a los personajes extra
	for i := range personajesExtras {
		personajesExtras[i].Imagen1URL = baseURL + ensureLeadingSlash(personajesExtras[i].Imagen1URL)
		personajesExtras[i].Imagen2URL = baseURL + ensureLeadingSlash(personajesExtras[i].Imagen2URL)
	}

	// 3️⃣ Procesar cada anime
	for i := range candidatos {
		anime := &candidatos[i]

		anime.Imagen1URL = baseURL + "/" + anime.Imagen1URL
		anime.Imagen2URL = baseURL + "/" + anime.Imagen2URL

		for j := range anime.Characters {
			anime.Characters[j].Imagen1URL = baseURL + ensureLeadingSlash(anime.Characters[j].Imagen1URL)
			anime.Characters[j].Imagen2URL = baseURL + ensureLeadingSlash(anime.Characters[j].Imagen2URL)
		}

		bloque := model.AnimeYPersonajesImagen{
			Anime:      *anime,
			Personajes: personajesExtras, // personajes que no pertenecen al anime
		}

		todos.Todos = append(todos.Todos, bloque)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "success",
		"data":    todos,
		"message": "Animes y personajes encontrados correctamente",
	})
}

// Asegura que la URL tenga prefijo "/"
func ensureLeadingSlash(url string) string {
	if !strings.HasPrefix(url, "/") {
		return "/" + url
	}
	return url
}
