package model

type Anime struct {
	ID                 uint         `json:"id" gorm:"primaryKey"`
	Dificultad         uint         `json:"dificultad"` // Del 1 al 3
	NameLatino         string       `json:"namelatino"`
	NameIngles         string       `json:"nameingles"`
	NameJapon          string       `json:"namejapon"`
	Imagen1URL         string       `json:"imagen1url"`
	Imagen2URL         string       `json:"imagen2url"`
	Descripcion1       string       `json:"descripcion1"`
	Descripcion2       string       `json:"descripcion2"`
	Categories         []Category   `json:"categories" gorm:"many2many:anime_categories"`
	Characters         []Character  `gorm:"foreignKey:AnimeID"` // Relación 1:N
	Pistas             []PistaAnime `gorm:"foreignKey:AnimePista"`
	EscribirPersonajes bool         `json:"escribir_personajes" gorm:"default:false"`
}

type AnimeGenero struct {
	Categoria string  `json:"categoria"`
	Animes    []Anime `json:"animes"`
}

type AnimeYPersonajes struct {
	Anime      Anime       `json:"anime"`
	Personajes []Character `json:"personajes"`
}

type AnimeYPersonajesImagen struct {
	Anime      Anime       `json:"anime"`
	Personajes []Character `json:"personajes"`
}

type TodosAnimeYPersonajesImagen struct {
	Todos []AnimeYPersonajesImagen `json:"todos"`
}
