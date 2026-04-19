package models

import "time"

type Card struct{
	ID int64 `json:"id" db:"id" gorm:"primaryKey;autoIncrement"`
	PublicID int64 `json:"public_id" db:"public_id"`
	ListID int64	`json:"list_id" db:"list_id" gorm:"column:list_id"`
	Title string	`json:"title" db:"title"`
	Description string	`json:"description" db:"description"`
	DueDate *time.Time 	`json:"due_date,omitempty" db:"due_date"`
	Position int	`json:"position" db:"position"`
	CreatedAt time.Time	`json:"created_at" db:"created_at"`
}