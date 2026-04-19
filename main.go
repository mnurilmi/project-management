package main

import (
	"log"
	"project-management/config"
	"project-management/controllers"
	"project-management/database/seeds"
	"project-management/repositories"
	"project-management/routes"
	"project-management/services"

	"github.com/gofiber/fiber/v3"
)

func main(){
	config.LoadEnv()
	config.ConnectDB()

	seeds.SeedAdmin()

	app := fiber.New()

	userRepo := repositories.NewUserRepository()
	userService := services.NewUserService(userRepo)
	userController := controllers.NewUserController(userService)

	routes.Setup(app, userController)

	port := config.AppConfig.AppPort
	log.Println("Server is running on port: ", port)
	log.Fatal(app.Listen(":"+port))
}