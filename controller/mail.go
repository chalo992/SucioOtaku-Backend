package controller

import (
	"SO/config"
	"SO/database"
	"SO/model"
	"fmt"
	"math/rand"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func MensajePorCorreo(c *fiber.Ctx) error {
	var mensaje struct {
		Titulo string `json:"titulo"`
		Msj    string `json:"mensaje"`
	}
	if err := c.BodyParser(&mensaje); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "JSON inválido",
		})
	}

	var usuarios []model.User
	db := database.DB

	if err := db.Find(&usuarios).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error",
		})
	}

	subject := mensaje.Titulo

	for _, user := range usuarios {
		body := fmt.Sprintf(`
Hola %s,

%s
`, user.UserName, mensaje.Msj)

		err := config.MailSender.SendMail([]string{user.Email}, subject, body)

		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status":  "Error",
				"message": "Error al enviar el email",
			})
		}
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "Success",
		"message": "Emails enviados correctamente",
	})
}

func WelcomeMail(c *fiber.Ctx, user *model.User) error {
	subject := "¡Bienvenido/a a SucioOtaku!"
	body := fmt.Sprintf(`
Hola %s,

¡Gracias por unirte a SucioOtaku! Es un placer tenerte en nuestra comunidad.

Aquí podrás disfrutar de juegos, trivias, rankings y muchas otras sorpresas que tenemos preparadas para los verdaderos fanáticos del anime.

Explorá, divertite y compartí tu pasión por el anime.

¡Nos alegra tenerte con nosotros!

El equipo de SucioOtaku.
`, user.UserName)

	err := config.MailSender.SendMail([]string{user.Email}, subject, body)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al enviar el email",
		})
	}

	return nil
}

func RecuperarContraseña(c *fiber.Ctx) error {
	db := database.DB
	var req struct {
		Email string `json:"email"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "Solicitud inválida",
		})
	}

	//fmt.Println("correo: " + req.Email)

	var user model.User
	if err := db.Where("LOWER(email) = ?", strings.ToLower(req.Email)).First(&user).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"status":  "Error",
			"message": "Correo no registrado",
		})
	}

	// Código de 5 dígitos
	rand.Seed(time.Now().UnixNano())
	codigo := rand.Intn(90000) + 10000
	//fmt.Println("codigo generado: ", codigo)

	hashedCode, err := bcrypt.GenerateFromPassword([]byte(strconv.Itoa(codigo)), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al generar el código",
		})
	}

	user.ResetCode = string(hashedCode)
	user.ResetExpires = time.Now().Add(20 * time.Minute)

	if err := db.Save(&user).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al guardar el código",
		})
	}

	// Enviar mail + generar token
	err = EnviarMailCodigo(user.Email, codigo)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al enviar el correo",
		})
	}

	// Retornar token si lo necesitás en frontend
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "success",
		"message": "Correo enviado con instrucciones para recuperar la contraseña",
	})
}

func EnviarMailCodigo(mail string, codigo int) error {

	num := strconv.Itoa(codigo)

	subject := "Recuperación de contraseña - SucioOtaku"
	body := fmt.Sprintf(`
Hola,

Recibimos una solicitud para restablecer tu contraseña en SucioOtaku.

Tu código de recuperación es: %s

Si no solicitaste este cambio, por favor ignorá este mensaje.

Saludos,
El equipo de SucioOtaku.
`, num)

	err := config.MailSender.SendMail([]string{mail}, subject, body)
	if err != nil {
		return err
	}

	return nil
}

func VerificarCodigo(c *fiber.Ctx) error {
	jwtSecret := []byte(os.Getenv("JWT_SECRET"))
	db := database.DB
	var req struct {
		Email string `json:"email"`
		Code  string `json:"code"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "Solicitud inválida",
		})
	}

	// Buscar usuario por email
	var user model.User
	if err := db.Where("LOWER(email) = ?", strings.ToLower(req.Email)).First(&user).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"status":  "Error",
			"message": "Correo no encontrado",
		})
	}

	// Verificar si el código ha expirado
	if time.Now().After(user.ResetExpires) {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"status":  "Error",
			"message": "El código ha expirado, solicita una nuevo",
		})
	}

	// Comparar el código ingresado con el almacenado
	if err := bcrypt.CompareHashAndPassword([]byte(user.ResetCode), []byte(req.Code)); err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"status":  "Error",
			"message": "Código inválido",
		})
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"email":  req.Email,
		"codigo": req.Code,
		"exp":    time.Now().Add(10 * time.Minute).Unix(),
	})

	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		return err
	}

	// Código válido, permitir al usuario cambiar la contraseña
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "success",
		"token":   tokenString,
		"message": "Código verificado. Continúa con el cambio de contraseña.",
	})
}

func CambiarContraseña(c *fiber.Ctx) error {
	db := database.DB
	var req struct {
		Email          string `json:"email"`
		Password       string `json:"password"`
		RepeatPassword string `json:"repeatpassword"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "Solicitud inválida1",
		})
	}

	var user model.User
	if err := db.Where("LOWER(email) = ?", strings.ToLower(req.Email)).First(&user).Error; err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "Solicitud inválida",
		})
	}

	if len(req.Password) < 8 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "La contraseña debe contener 8 caracteres mínimos, entre ellos al menos una mayúscula y un número",
		})
	}

	if req.Password != req.RepeatPassword {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "Las contraseñas no coinciden",
		})
	}

	tieneMayuscula, _ := regexp.MatchString(`[A-Z]`, req.Password)

	if !tieneMayuscula {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "La contraseña debe contener por lo menos una mayúscula",
		})
	}

	tieneNumero, _ := regexp.MatchString(`[0-9]`, req.Password)

	if !tieneNumero {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "La contraseña debe contener por lo menos un número",
		})
	}

	password, err := HashPassword(req.Password)

	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "Solicitud inválida",
		})
	}

	user.Password = password

	if err := db.Save(&user).Error; err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "Error",
			"message": "Solicitud inválida",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "succes",
		"message": "Contraseña cambiada con exito",
	})

}

func EnviarMailVidas(user model.User, cant int) error {
	subject := "¡Se han cargado tus vidas! - SucioOtaku"
	body := fmt.Sprintf(`
Hola %s,

¡Buenas noticias! Se han añadido %d vida(s) a tu cuenta en SucioOtaku.

Ya podés seguir participando en juegos, responder trivias y escalar en el ranking global.

¡Que sigas disfrutando la experiencia!

Saludos,
El equipo de SucioOtaku.
`, user.UserName, cant)

	err := config.MailSender.SendMail([]string{user.Email}, subject, body)
	if err != nil {
		return err
	}

	return nil
}

func CompletarRegistro(c *fiber.Ctx) error {
	db := database.DB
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

	rand.Seed(time.Now().UnixNano())
	codigo := rand.Intn(90000) + 10000

	subject := "Completar registro en SucioOtaku"

	body := fmt.Sprintf(`
Hola %s,

El código para completar tu registro es: %d
`, userRegister.UserName, codigo)

	err := config.MailSender.SendMail([]string{userRegister.Email}, subject, body)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "Error",
			"message": "Error al enviar el email",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "Success",
		"data":    codigo,
		"message": "Ingresá el código que se envió a " + userRegister.Email + " para completar tu registro",
	})
}
