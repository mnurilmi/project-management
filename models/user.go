package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct{
	ID int64 `json:"id" db:"id" gorm:"primaryKey"`
	PublicId uuid.UUID `json:"public_id" db:"public_id"`
	Name string `json:"name" db:"name"`
	Email string `json:"email" db:"email" gorm:"unique"`
	Password string `json:"password" db:"password" gorm:"column:password"`
	Role string	`json:"role" db:"role"`
	CreatedAt time.Time	`json:"created_at" db:"created_at"`
	UpdatedAt time.Time	`json:"updated_at" db:"updated_at"`
	DeletedAt gorm.DeletedAt	`json:"-" gorm:"index"`
}

type UserResponse struct{
	PublicId uuid.UUID `json:"public_id"`
	Name string `json:"name"`
	Email string `json:"email"`
	Role string	`json:"role"`
	CreatedAt time.Time	`json:"created_at"`
	UpdatedAt time.Time	`json:"updated_at"`
	DeletedAt gorm.DeletedAt	`json:"-"`
}

type LoginBody struct{
	Email string `json:"email"`
	Password string	`json:"password"`
}