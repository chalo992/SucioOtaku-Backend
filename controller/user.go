package controller

import (
	"SO/config"
	"SO/database"
	"SO/model"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// GET /users
// GET /user/:id
func GetUser(c *fiber.Ctx) error {
	fmt.Println("entra")
	db := database.DB
	id := c.Params("id")

	if id != "" {
		return getUserByID(c, db, id)
	} else {
		return getAllUsers(c, db)
	}
}

func getUserByID(c *fiber.Ctx, db *gorm.DB, id string) error {
	var user model.User
	if err := db.First(&user, "id = ?", id).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Usuario no encontrado",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"status": "success", "data": user, "message": "Usuario encontrado"})
}

func getAllUsers(c *fiber.Ctx, db *gorm.DB) error {
	var users []model.User
	if err := db.Find(&users).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al encontrar los usuarios",
		})

	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"status": "success", "data": users, "message": "Usuarios encontrados"})
}

// POST /user/player
func CreateUserPlayer(c *fiber.Ctx) error {
	return createUser(c, "player")
}

// POST /user/admin
func CreateUserAdmin(c *fiber.Ctx) error {
	return createUser(c, "admin")
}

func createUser(c *fiber.Ctx, rol string) error {
	db := database.DB
	user := new(model.User)
	var userRegister model.UserRegister

	if err := c.BodyParser(&userRegister); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "Faltan datos en el JSON",
		})
	}

	if utf8.RuneCountInString(userRegister.UserName) > 20 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "El nombre de usuario no debe tener más de 20 caracteres",
		})
	}

	var userRegistrado model.User
	if err := db.Where("LOWER(user_name) = ?", strings.ToLower(userRegister.UserName)).First(&userRegistrado).Error; err == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Usuario ya registrado",
		})
	}

	if err := db.Where("LOWER(email) = ?", strings.ToLower(userRegister.Email)).First(&userRegistrado).Error; err == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Email ya registrado",
		})
	}

	if strings.Contains(userRegister.UserName, "@") {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "El nombre de usuario no puede contener el carácter '@'",
		})
	}

	if len(userRegister.Password) < 8 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "La contraseña debe contener 8 caracteres mínimos, entre ellos al menos una mayúscula y un número",
		})
	}

	if userRegister.Password != userRegister.RepeatPassword {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "Las contraseñas no coinciden",
		})
	}

	tieneMayuscula, _ := regexp.MatchString(`[A-Z]`, userRegister.Password)

	if !tieneMayuscula {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "La contraseña debe contener por lo menos una mayúscula",
		})
	}

	tieneNumero, _ := regexp.MatchString(`[0-9]`, userRegister.Password)

	if !tieneNumero {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "La contraseña debe contener por lo menos un número",
		})
	}

	password, err := HashPassword(userRegister.Password)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al cifrar la contraseña",
		})
	}

	user.Password = password
	user.Email = userRegister.Email
	user.UserName = userRegister.UserName
	user.Rol = rol

	if err := db.Create(&user).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al crear el usuario",
		})
	}

	var t string
	if rol == "player" {
		token := CreateToken(*user)

		// Genera el token
		t, err = token.SignedString([]byte(config.SecretJWTKey))
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status":  "error",
				"message": "Error interno",
			})
		}
	}

	if err := WelcomeMail(c, user); err != nil {
		return err
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":   "Success",
		"rol":      user.Rol,
		"id":       user.ID,
		"username": user.UserName,
		"token":    t,
		"message":  "Usuario registrado correctamente",
	})
}

/*
func SumarPuntosUsuario(c *fiber.Ctx) error {
	db := database.DB

	user, ok := ObtenerUser(c)

	if !ok {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al obtener el usuario",
		})
	}

	// Parsear el puntaje que viene desde el body
	var body struct {
		Puntos int `json:"puntos"`
	}

	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al parsear el puntaje",
		})
	}

	// Sumar los puntos
	if int(user.Point)+body.Puntos >= 0 {
		user.Point += uint(body.Puntos)
		fmt.Println("suma")
		fmt.Println(user.Point)
	} else {
		user.Point = 0
	}

	user.VidasGastadas++
	fmt.Println("User ID:", user.ID, "Puntos:", user.Point)
	// Guardar los cambios
	result := db.Model(&model.User{}).Where("id = ?", user.ID).Updates(map[string]interface{}{
		"point":          user.Point,
		"vidas_gastadas": user.VidasGastadas,
	})

	if result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al sumar los puntos",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "success",
		"data":    user,
		"message": "Puntaje actualizado",
	})
}
*/

// PUT /user/:id
func EditarPerfilUser(c *fiber.Ctx) error {
	db := database.DB
	id := c.Params("id")
	var user model.User
	var uu model.UpdateUser

	if err := c.BodyParser(&uu); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "Faltan datos en el JSON",
		})
	}

	if uu.Email == "" || uu.UserName == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "Se deben completar todos los campos",
		})
	}

	if result := db.First(&user, id).Error; result != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Usuario no encontrado",
		})
	}

	var userExiste model.User
	if err := db.Where("email = ?", uu.Email).First(&userExiste).Error; err == nil {
		// El correo ya existe, verificamos si es de otro usuario
		if userExiste.ID != user.ID {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status":  "Error",
				"message": "Correo ya registrado",
			})
		}
	}

	var userNameExiste model.User
	if err := db.Where("user_name = ?", uu.UserName).First(&userNameExiste).Error; err == nil {
		if userNameExiste.ID != user.ID {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status":  "Error",
				"message": "Nombre de usuario ya registrado",
			})
		}
	}

	user.Email = uu.Email
	user.UserName = uu.UserName

	if err := db.Save(&user).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al actualizar el usuario",
		})
	}

	var userJSON model.UserJSON

	userJSON.ID = user.ID
	userJSON.Email = user.Email
	userJSON.UserName = user.UserName
	userJSON.Rol = user.Rol

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "Success",
		"data":    userJSON,
		"message": "Cambios guardados correctamente",
	})
}

// PUT /user/cambiar/contraseña/:id
func CambiarContraseñaUser(c *fiber.Ctx) error {
	db := database.DB
	id := c.Params("id")
	var user model.User
	var nuevaContraseña struct {
		ContraseñaActual   string `json:"contraseñaactual"`
		ContraseñaNueva    string `json:"contraseñanueva"`
		RepContraseñaNueva string `json:"repcontraseñanueva"`
	}

	if err := c.BodyParser(&nuevaContraseña); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Faltan datos en el formulario",
		})
	}

	if nuevaContraseña.ContraseñaActual == "" || nuevaContraseña.ContraseñaNueva == "" || nuevaContraseña.RepContraseñaNueva == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "Se deben completar todos los campos",
		})
	}

	if err := db.First(&user, id).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al buscar el usuario",
		})
	}

	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(nuevaContraseña.ContraseñaActual))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Contraseña actual incorrecta",
		})
	}

	if nuevaContraseña.ContraseñaNueva != nuevaContraseña.RepContraseñaNueva {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "La nueva contraseña y repetir nueva contraseña no coinciden",
		})
	}

	password, err := HashPassword(nuevaContraseña.ContraseñaNueva)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al cifrar la contraseña",
		})
	}

	user.Password = password

	if err := db.Save(user).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al cambiar la contraseña",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "Success",
		"message": "Contraseña cambiada con exito",
	})
}

// GET / user / topUsers
func TopTenUsersPoints(c *fiber.Ctx) error {
	db := database.DB
	var users []model.User

	if err := db.Where("rol = ?", "player").Order("point desc, id asc").Limit(10).Find(&users).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al obtener los 10 usuarios con mayor puntaje",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "Success",
		"data":    users,
		"message": "Los mejores 10 usuarios encontrados correctamente",
	})
}

// DELETE /user/:id
func Delete(c *fiber.Ctx) error {
	db := database.DB
	id := c.Params("id")
	var user model.User

	if result := db.First(&user, id).Error; result != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Usuario no encontrado",
		})
	}

	if result := db.Delete(&user, id).Error; result != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al borrar el usuario",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "Success",
		"message": "Usuario borrado correctamente",
	})

}

// Funciones auxiliares en algún archivo utils o services

func RechargeLives(user *model.User) bool {
	now := time.Now()

	if user.Lives >= 5 {
		return false
	}

	if user.LastLifeUpdated.IsZero() {
		// Si es la primera vez, iniciar el contador
		user.LastLifeUpdated = now
		return false
	}

	// Calcular cuántos bloques de 3 horas pasaron desde la última recarga
	hoursPassed := now.Sub(user.LastLifeUpdated)
	livesToAdd := int(hoursPassed / (3 * time.Hour))

	if livesToAdd <= 0 {
		return false
	}

	user.Lives += uint(livesToAdd)
	if user.Lives > 5 {
		user.Lives = 5
	}

	// Avanzar el reloj interno solo por la cantidad de vidas agregadas
	user.LastLifeUpdated = user.LastLifeUpdated.Add(time.Duration(livesToAdd) * 3 * time.Hour)

	return true
}

func NextRechargeAt(user model.User) *time.Time {
	if user.Lives < 5 && !user.LastLifeUpdated.IsZero() {
		next := user.LastLifeUpdated.Add(3 * time.Hour)
		now := time.Now()
		if next.After(now) {
			return &next
		}
	}
	return nil
}

// Handler PlayGame

func PlayGame(c *fiber.Ctx) error {
	db := database.DB

	userID, ok := c.Locals("userID").(uint)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"status":  "error",
			"message": "No se pudo obtener el ID del usuario",
		})
	}

	var user model.User
	if err := db.First(&user, userID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"status":  "error",
			"message": "Usuario no encontrado",
		})
	}

	// Recargar vidas si corresponde
	updated := RechargeLives(&user)
	if updated {
		// Guardar solo si hubo cambio por recarga
		if err := db.Save(&user).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status":  "error",
				"message": "No se pudo actualizar el usuario",
			})
		}
	}

	if user.Lives == 0 {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"status":  "error",
			"message": "No te quedan oportunidades. Esperá a que se recargue una.",
		})
	}

	if user.Lives == 5 {
		user.LastLifeUpdated = time.Now()
	}

	user.Lives--

	// Guardar cambios después de consumir vida, sin modificar LastLifeUpdated
	if err := db.Save(&user).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "No se pudo actualizar el usuario",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":        "success",
		"message":       "Juego iniciado con éxito",
		"attempts_left": user.Lives,
	})
}

// Handler GetAttempts

func GetAttempts(c *fiber.Ctx) error {
	db := database.DB

	userID, ok := c.Locals("userID").(uint)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"status":  "error",
			"message": "No se pudo obtener el ID del usuario",
		})
	}

	var user model.User
	if err := db.First(&user, userID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"status":  "error",
			"message": "Usuario no encontrado",
		})
	}

	if RechargeLives(&user) {
		_ = db.Save(&user)
	}

	nextRechargeAt := NextRechargeAt(user)

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"attempts_left":    user.Lives,
		"next_recharge_at": nextRechargeAt,
	})
}

// Handler IniciarJuego

func IniciarJuego(c *fiber.Ctx) error {
	token := c.Locals("user").(*jwt.Token)
	claims := token.Claims.(jwt.MapClaims)

	userIDFloat, ok := claims["id"].(float64)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "ID de usuario inválido en token",
		})
	}
	userID := uint(userIDFloat)

	db := database.DB
	var user model.User

	if err := db.First(&user, userID).Error; err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Usuario no encontrado",
		})
	}

	if RechargeLives(&user) {
		_ = db.Save(&user)
	}

	if user.Lives == 0 {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "No te quedan vidas.",
		})
	}

	if user.Lives == 5 {
		user.LastLifeUpdated = time.Now()
	}

	user.Lives--
	user.VidasGastadas++
	tipo := c.Params("tipo")

	switch tipo {
	case "adivina_anime":
		user.IntentosAnime++
	case "adivina_anime_personaje":
		user.IntentosAnimePersonaje++
	case "adivina_personaje":
		user.IntentosPersonaje++
	case "pista":
		user.IntentosPistas++
	case "genero":
		user.IntentosGenero++
	case "escribe_personajes":
		user.IntentosEscribePersonajes++
	case "pasapalabra":
		user.IntentosPasapalabra++
	case "seleccionar_imagen":
		user.IntentosPersonajeAnime++
	case "memory_game":
		user.IntentosMemoryGame++
	default:
		return c.Status(400).JSON(fiber.Map{"error": "Campo inválido"})
	}
	// NO hacer: user.LastLifeUpdated = time.Now() aquí

	sessionToken := uuid.New().String()

	gameSession := model.GameSession{
		UserID:    user.ID,
		GameMode:  tipo, //"adivina_anime", // o el nombre que uses
		Token:     sessionToken,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(7*time.Minute + 30*time.Second),
		Used:      false,
	}

	if err := db.Create(&gameSession).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Error creando sesión de juego"})
	}

	if err := db.Save(&user).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Error al descontar vida.",
		})
	}
	return c.JSON(fiber.Map{
		"vidas":         user.Lives,
		"msg":           "Juego iniciado.",
		"session_token": sessionToken,
	})
}

// POST /api/user/cargar/vidas
func CompletarVidasUser(c *fiber.Ctx) error {
	db := database.DB

	var userVidas struct {
		UserName string `json:"username"`
		Cant     uint   `json:"cant"`
	}

	var user model.User

	if err := c.BodyParser(&userVidas); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "Faltan datos en el json",
		})
	}

	fmt.Println(userVidas.UserName)

	if err := db.Where("user_name = ?", userVidas.UserName).First(&user).Error; err != nil {

		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al buscar el usuario",
		})
	}

	user.Lives += userVidas.Cant

	if err := db.Save(&user).Error; err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al sumar las vidas del usuario",
		})
	}

	err := EnviarMailVidas(user, int(userVidas.Cant))

	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al enviar el email al usuario",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "Success",
		"data":    user,
		"message": "Vidas cargadas exitosamente",
	})

}

// GET/api/user/rank
func GetPositionUserRank(c *fiber.Ctx) error {
	db := database.DB
	var user model.User
	var pos int64

	id := c.Params("id")

	if err := db.First(&user, id).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al obtener el usuario",
		})
	}

	if err := db.Model(&model.User{}).
		Where("rol = ?", "player").
		Where("point > ? OR (point = ? AND id < ?)", user.Point, user.Point, user.ID).
		Count(&pos).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al obtener la posicion del usuario",
		})
	}

	pos += 1

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "Success",
		"data":    pos,
		"message": "Posicion del usuario encontrado correctamente",
	})
}
