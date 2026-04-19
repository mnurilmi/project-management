package services

import (
	"errors"
	"project-management/models"
	"project-management/repositories"
	"project-management/utils"

	"github.com/google/uuid"
)

//Service layer berisi bisnis bisnis logic

type UserService interface{
	Register(user *models.User)error
	Login(email, password string)(*models.User, error)
}

type userService struct{
	repo repositories.UserRepository
}

func NewUserService(repo repositories.UserRepository)UserService{
	return &userService{repo: repo}
}

func (s *userService)Register(user *models.User)error{
	//Check registered email
	existingUser, _ := s.repo.FindByEmail(user.Email)
	if existingUser.ID != 0{
		return errors.New("email already registered")
	}

	//Password Hashing
	hashedPassword, err := utils.HashPassword(user.Password)
	if err!=nil{
		return err
	}

	user.Password = hashedPassword

	//Check Role
	user.Role = "user"
	user.PublicId = uuid.New()

	//Save the user
	return s.repo.Create(user)
}

func (s *userService)Login(email, password string)(*models.User, error){
	user, err := s.repo.FindByEmail(email)
	if err!=nil{
		return nil, errors.New("invalid password credential")
	}

	if !utils.CheckPasswordHash(password, user.Password){
		return nil, errors.New("invalid hash credential")
	}
	return user, nil

}