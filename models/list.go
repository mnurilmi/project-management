package models

import (
	"time"

	"github.com/google/uuid"
)

type List struct{
	ID int64 `json:"id" db:"id" gorm:"primaryKey;autoIncreament"`
	PublicID uuid.UUID `json:"public_id" db:"public_id"`
	BoardPublicID uuid.UUID `json:"board_public_id" db:"board_public_id" gorm:"board_public_id"`
	Title string `json:"title" db:"title"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	BoardID int64 `json:"board_id" db:"board_id"`
}