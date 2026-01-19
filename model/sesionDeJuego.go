package model

import "time"

type GameSession struct {
	ID        uint `gorm:"primaryKey"`
	UserID    uint
	GameMode  string // ejemplo: "adivina_anime"
	Token     string `gorm:"uniqueIndex"` // token único
	CreatedAt time.Time
	Used      bool      // ya se usó para sumar puntos
	ExpiresAt time.Time // opcional: para que expire la sesión
}
