package model

type PistaAnimeCharacter struct {
	Animes     []Anime     `json:"animes"`
	Characters []Character `json:"characters"`
}
