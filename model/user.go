package model

import "time"

type User struct {
	ID              uint      `json:"id" gorm:"primaryKey"`
	Email           string    `json:"email" gorm:"uniqueIndex;not null"`
	UserName        string    `json:"username" gorm:"uniqueIndex;not null"`
	Password        string    `json:"password" gorm:"not null"`
	Rol             string    `json:"rol" gorm:"not null;default:'user'"`
	Point           int       `json:"point" gorm:"default:0"`
	ResetCode       string    `json:"resetcode" gorm:"default:null"`    // Puede ser nil si no se usa
	ResetExpires    time.Time `json:"resetexpires" gorm:"default:null"` // Puede ser nil si no se usa
	Lives           uint      `json:"lives" gorm:"default:5"`           // Cantidad de oportunidades actuales (0-5)
	VidasGastadas   int       `json:"vidas_gastadas" gorm:"default:0"`
	LastLifeUpdated time.Time `json:"last_life_updated" gorm:"default:CURRENT_TIMESTAMP"` // Última vez que se actualizó vidas

	CreatedAt time.Time `json:"fecha_creacion"`

	PuntosAnime   int `json:"puntos_anime" gorm:"default:0"`
	IntentosAnime int `json:"intentos_anime" gorm:"default:0"`

	PuntosPersonaje   int `json:"puntos_personajes" gorm:"default:0"`
	IntentosPersonaje int `json:"intentos_personaje" gorm:"default:0"`

	PuntosGenero   int `json:"puntos_genero" gorm:"default:0"`
	IntentosGenero int `json:"intentos_genero" gorm:"default:0"`

	PuntosAnimePersonaje   int `json:"puntos_anime_personaje" gorm:"default:0"`
	IntentosAnimePersonaje int `json:"intentos_anime_personaje" gorm:"default:0"`

	PuntosPasapalabra   int `json:"puntos_pasapalabra" gorm:"default:0"`
	IntentosPasapalabra int `json:"intentos_pasapalabra" gorm:"default:0"`

	PuntosPistas   int `json:"puntos_pistas" gorm:"default:0"`
	IntentosPistas int `json:"intentos_pistas" gorm:"default:0"`

	PuntosPersonajeAnime   int `json:"puntos_personaje_anime" gorm:"default:0"`
	IntentosPersonajeAnime int `json:"intentos_personaje_anime" gorm:"default:0"`

	PuntosEscribePersonajes   int `json:"puntos_escribe_personajes" gorm:"default:0"`
	IntentosEscribePersonajes int `json:"intentos_escribe_personajes" gorm:"default:0"`

	PuntosMemoryGame   int `json:"puntos_memory_game" gorm:"default:0"`
	IntentosMemoryGame int `json:"intentos_memory_game" gorm:"default:0"`
}

type UserRegister struct {
	Email          string `json:"email" gorm:"uniqueIndex;not null"`
	UserName       string `json:"username" gorm:"uniqueIndex;not null"`
	Password       string `json:"password" gorm:"not null"`
	RepeatPassword string `json:"repeatpassword" gorm:"not null"`
}

type UserJSON struct {
	ID       uint   `json:"id" gorm:"primaryKey"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	UserName string `json:"username"`
	Rol      string `json:"rol"`
}

type UpdateUser struct {
	Email    string `json:"email"`
	UserName string `json:"username"`
}
