package model

type PistaAnime struct {
	ID         uint   `json:"id" gorm:"primaryKey"`
	Pista      string `json:"pista"`
	AnimePista uint   `json:"anime_id"`
}

type Pistas struct {
	NombreAnimej string       `json:"nombreanimej"`
	PistasAnime  []PistaAnime `json:"pistasanime"`
}

type UpdatePistas struct {
	AnimeID     uint     `json:"animeid"`
	PistasAnime []string `json:"pistasanime"`
}
