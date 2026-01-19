package model

type Category struct {
	ID     uint    `json:"id" gorm:"primaryKey"`
	Type   string  `json:"type"`
	Animes []Anime `gorm:"many2many:anime_categories"`
}
