package routes

import (
	"log"
	"project-management/controllers"

	"github.com/gofiber/fiber/v3"
	"github.com/joho/godotenv"
)

func Setup(app *fiber.App, uc *controllers.UserController){
	if err := godotenv.Load(); err!=nil{
		log.Fatal("error loading .env file")
	}

	app.Post("/v1/auth/register", uc.Register)
	app.Post("/v1/auth/login", uc.Login)
	
}