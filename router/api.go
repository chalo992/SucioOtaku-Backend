package router

import (
	"SO/controller"
	"SO/middleware"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/websocket/v2"
)

func Init(app *fiber.App) {
	api := app.Group("/api")

	api.Get("/chat/ultimos", middleware.ProtectedHandler(), controller.UltimosMensajes)
	// Ruta WebSocket
	app.Get("/ws", websocket.New(controller.ChatGlobal))
	// Iniciar goroutine de difusión
	controller.StartMessageHandler()

	auth := api.Group("/auth")
	auth.Post("login", controller.Login)

	userOtraValidacion := api.Group("/usuario")
	userOtraValidacion.Post("/player", controller.CreateUserPlayer)

	user := api.Group("/user")
	user.Use(middleware.ProtectedHandler())
	user.Post("/admin", middleware.ExtractRolAdmin, controller.CreateUserAdmin)
	user.Get("/jugar", middleware.ExtractUserID(), controller.PlayGame)
	user.Get("/attempts", middleware.ExtractUserID(), controller.GetAttempts)
	user.Get("/rank/:id", middleware.ValidarPropietario(), controller.GetPositionUserRank)
	user.Post("/juego/iniciar/:tipo", middleware.ExtractUserID(), controller.IniciarJuego)
	//user.Post("/puntaje", controller.SumarPuntosUsuario)
	user.Get("/", middleware.ExtractRolAdmin, controller.GetUser)
	user.Get("/:id", controller.GetUser)
	user.Put("/:id", middleware.ValidarPropietario(), controller.EditarPerfilUser)
	user.Delete("/:id", middleware.ExtractRolAdmin, controller.Delete)
	user.Get("/top/users", controller.TopTenUsersPoints)
	user.Post("/cargar/vidas", middleware.ExtractRolAdmin, controller.CompletarVidasUser)
	user.Put("/cambiar/contrasena/:id", middleware.ValidarPropietario(), controller.CambiarContraseñaUser)

	anime := api.Group("/anime")
	anime.Use(middleware.ProtectedHandler())
	anime.Post("/", middleware.ExtractRolAdmin, controller.CreateAnime)
	anime.Get("/", middleware.ExtractRolAdmin, controller.GetAnime)
	anime.Get("/:type", middleware.ExtractRolAdmin, controller.GetAnime)
	anime.Get("/dificultad/:dificultad1/:dificultad2", controller.GetAnimeDificultad) // GET /anime/dificultad/:dificultad
	anime.Get("/dificultad/facil", controller.GetAnimeDificultadFacil)
	anime.Get("/por/genero", controller.GetAnimePorGenero)
	anime.Get("/por/personaje/:dificultad1/:dificultad2", controller.GetAnimePorPersonaje)
	anime.Get("/por/personaje/facil", controller.GetAnimePorPersonajeFacil)
	anime.Get("/al/azar", controller.GetAnimeAlAzar)
	anime.Get("/al/azar/imagen", controller.GetAnimeAlAzarImgagen)
	anime.Put("/:id", middleware.ExtractRolAdmin, controller.UpdateAnime)
	anime.Patch("/habilitar/:id", middleware.ExtractRolAdmin, controller.HabilitarEscribirPersonajes)
	anime.Delete("/:id", middleware.ExtractRolAdmin, controller.DeleteAnime)
	anime.Post("/pistas/crear/:id", middleware.ExtractRolAdmin, controller.CargarPistas) //agrego las pistas buscando por el nombre del anime en japones
	anime.Put("/pistas/:id", middleware.ExtractRolAdmin, controller.UpdatePistas)        //actualizo las pistas segun el id del anime

	category := api.Group("/category")
	category.Use(middleware.ProtectedHandler())
	category.Post("/", middleware.ExtractRolAdmin, controller.CreateCategory) // Cargar una nueva categoria
	category.Get("/", middleware.ExtractRolAdmin, controller.GetCategory)
	category.Get("/:id", middleware.ExtractRolAdmin, controller.GetCategory)
	category.Get("/anime/:id", middleware.ExtractRolAdmin, controller.GetAnimeCategory)
	category.Put("/:id", middleware.ExtractRolAdmin, controller.UpdateCategory)
	category.Delete("/:id", middleware.ExtractRolAdmin, controller.DeleteCategory)

	character := api.Group("/character")
	character.Use(middleware.ProtectedHandler())
	character.Post("/", middleware.ExtractRolAdmin, controller.CreateCharacter)
	character.Get("/", middleware.ExtractRolAdmin, controller.GetCharacter)
	character.Get("/:type", middleware.ExtractRolAdmin, controller.GetCharacter)
	character.Get("/anime/:animeId", middleware.ExtractRolAdmin, controller.GetCharactersAnime)
	character.Get("/get/:id", middleware.ExtractRolAdmin, controller.GetCharacterByID)
	character.Get("/dificultad/:dificultad1/:dificultad2", controller.GetPersonajesDificultad)
	character.Get("/dificultad/facil", controller.GetPersonajesFacil)
	character.Delete("/:id", middleware.ExtractRolAdmin, controller.DeleteCharacter)
	character.Put("/:id", middleware.ExtractRolAdmin, controller.UpdateCharacter)
	character.Post("/pistas/crear/:id", middleware.ExtractRolAdmin, controller.CargarPistasCharacter)
	character.Put("/pistas/:id", middleware.ExtractRolAdmin, controller.UpdatePistasCharacter) //actualizo las pistas segun el id del personaje

	pista := api.Group("/pista")
	pista.Use(middleware.ProtectedHandler())
	pista.Get("/", controller.GetAnimeORAcharacterPistas)

	juego := api.Group("juego")
	juego.Use(middleware.ProtectedHandler())
	juego.Get("/pasapalabra", controller.GetPasapalabra)
	juego.Get("/memory", controller.MemoriaJuego)

	mail := api.Group("/mail")
	mail.Post("/recuperar-contrasena", controller.RecuperarContraseña)
	mail.Post("/verificar-codigo", controller.VerificarCodigo)
	mail.Post("/completarRegistro", controller.CompletarRegistro)
	mail.Post("/cambiar-contrasena", middleware.ValidarCodigoReset(), controller.CambiarContraseña)
	mail.Post("/mandarEmailTodos", middleware.ProtectedHandler(), middleware.ExtractRolAdmin, controller.MensajePorCorreo)

	//Puntos e itentos
	puntos := api.Group("/puntos")

	//puntos.Use(middleware.ValidarSesionMiddleware)
	puntos.Use(middleware.ProtectedHandler())
	puntos.Post("/AdivinaAnime/:tipo", middleware.ValidarSesionMiddleware, controller.SumarAdivinaElAnime)
	puntos.Post("/AdivinaPersonaje/:tipo", middleware.ValidarSesionMiddleware, controller.SumarAdivinaElPersonaje)
	puntos.Post("/AnimeGenero/:tipo", controller.SumarAnimePorGenero)
	puntos.Post("/AnimePorPersonaje/:tipo", controller.SumarAnimePorPersonaje)
	puntos.Post("/Pasapalabras/:tipo", controller.SumarPasapalabras)
	puntos.Post("/Pistas/:tipo", controller.SumarPistas)
	puntos.Post("/PersonajePorAnime/:tipo", controller.SumarPersonajesDelAnime)
	puntos.Post("/EscribePersonajes/:tipo", controller.SumarEscribeLosPersonajes)
	puntos.Post("/MemoryGame/:tipo", middleware.ValidarSesionMiddleware, controller.SumarMemoryGame)

}
