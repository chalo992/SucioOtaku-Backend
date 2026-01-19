package model

type Character struct {
	ID           uint             `json:"id" gorm:"primaryKey"`
	Name         string           `json:"name"`
	Apellido     string           `json:"apellido"`
	AnimeID      uint             `json:"anime_id"`
	Anime        Anime            `gorm:"constraint:OnDelete:CASCADE;"` // Referencia al anime
	Dificultad   uint             `json:"dificultad"`
	Imagen1URL   string           `json:"imagen1url"`
	Imagen2URL   string           `json:"imagen2url"`
	Descripcion1 string           `json:"descripcion1"`
	Descripcion2 string           `json:"descripcion2"`
	Pistas       []PistaCharacter `gorm:"foreignKey:CharacterID"`
}
