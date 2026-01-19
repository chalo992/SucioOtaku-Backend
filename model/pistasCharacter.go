package model

type PistaCharacter struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Pista       string    `json:"pista"`
	CharacterID uint      `json:"character_id"`
	Character   Character `gorm:"constraint:OnDelete:CASCADE;"`
}

type UpdatePistasCharacter struct {
	PistasCharacter []string `json:"pistascharacter"`
}
