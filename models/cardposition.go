package models

import (
	"project-management/models/types"

	"github.com/google/uuid"
)

type CardPosition struct{
	ID int64 `json:"id" db:"id" gorm:"primaryKey;autoIncrement"`
	PublicID uuid.UUID `json:"public_id" db:"public_id" gorm:"type:uuid;not null"`
	ListID int64 `json:"list_id" db:"list_id" gorm:"column:list_id;not null"`
	CardOrder types.UUIDArray `json:"card_order" db:"card_order" gorm:"type:uuid[]"`
}