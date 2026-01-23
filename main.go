package main

import (
	"SO/config"
	"SO/controller"
	"SO/database"
	"SO/router"
	"math/rand"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func main() {
	config.ConfigServer()
	rand.Seed(time.Now().UnixNano())
	database.Connect()

	app := fiber.New()
	app.Use(cors.New(cors.Config{
		AllowOrigins: config.Config_URL_Origin,
		AllowMethods: "GET,POST,PUT,PATCH,DELETE,OPTIONS",
	}))

	app.Static("/imagenes", "./imagenes")

	controller.StartCleanupRoutine()
	router.Init(app)
	app.Listen(config.ServerHost)
}
