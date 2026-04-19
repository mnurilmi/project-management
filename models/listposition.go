package models

import (
	"project-management/models/types"

	"github.com/google/uuid"
)

type ListPosition struct{
	ID int64 `json:"id" db:"id" gorm:"primaryKey;autoIncrement"`
	PublicID uuid.UUID `json:"public_id" db:"public_id"`
	BoardID int64 `json:"board_id" db:"board_id" gorm:"column:board_id"`
	ListOrder types.UUIDArray `json:"list_order"`
}