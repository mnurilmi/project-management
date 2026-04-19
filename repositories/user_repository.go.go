package repositories

import (
	"project-management/config"
	"project-management/models"
)

//Repository penghubung ke query database

//Interface
type UserRepository interface{
	Create(user *models.User) error
	FindByEmail(email string)(*models.User, error)
}

//Implementation (Encapsulation)
type userRepository struct{}

func NewUserRepository() UserRepository{
	return &userRepository{}
}

func (r *userRepository)Create(user *models.User) error{
	return config.DB.Create(user).Error
}

func (r *userRepository)FindByEmail(email string)(*models.User, error){
	var user models.User
	err := config.DB.Where("email = ?", email).First(&user).Error
	return &user, err
}