package database

import (
	"SO/config"
	"SO/model"
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	// Obtiene la configuración de la base de datos desde el paquete config
	configDB := config.ConfigDB

	// Construye la cadena DSN para PostgreSQL
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		configDB.Host,
		configDB.Port,
		configDB.User,
		configDB.Pass,
		configDB.Name,
	)

	// Conecta a la base de datos PostgreSQL
	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(fmt.Sprintf("Fallo al conectar a la base de datos: %s!", err.Error()))
	}

	fmt.Println("¡Conectado a la base de datos!")

	// Migración automática del esquema
	err = DB.AutoMigrate(&model.User{}, &model.Anime{}, &model.Category{}, &model.Character{}, &model.PistaAnime{}, &model.PistaCharacter{}, &model.Message{}, &model.GameSession{})
	if err != nil {
		panic(fmt.Sprintf("Error al migrar el esquema: %s!", err.Error()))
	}
	fmt.Println("Esquemas migrados correctamente")
}
