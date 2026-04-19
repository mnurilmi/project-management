package models

import "github.com/google/uuid"

type Label struct{
	ID int64	`json:"id" db:"id" gorm:"primaryKey;autoIncrement"`
	PublicID uuid.UUID	`json:"public_id" db:"public_id"`
	Name string		`json:"name" db:"name"`
	Color string 	`json:"color" db:"color"`

}