package main

import (
	configs "backend/config"
	"backend/database"
	"backend/handlers"
	"backend/middleware"
	"backend/repository"
	"backend/services"
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
)

func main() {
	config := configs.Load()

	app := fiber.New()
	app.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:4200"},
		AllowHeaders:     []string{"Origin", "Content-type", "Authorization"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},
		AllowCredentials: true,
	}))
	app.Use(logger.New())

	database, err := database.NewConnectionDatabase(config.DBHost, config.DBPort, config.DBName, config.DBUser, config.DBPassword)
	if err != nil {
		log.Fatalf("error to connect database: %s", err)
	}

	authRepo := repository.NewAuthRepository(database)
	authService := services.NewAuthServices(authRepo, config.JWTSecret)
	authHandler := handlers.NewAuthHandler(authService)

	authGroup := app.Group("/api/auth")

	authGroup.Post("/login", authHandler.Login)
	authGroup.Post("/register", authHandler.Register)

	protectGroup := app.Group("/api/checkauth", middleware.AuthJWT(config.JWTSecret))

	protectGroup.Get("/me", authHandler.Me)

	port := config.Port
	if port == "" {
		port = "3000"
	}
	log.Fatal(app.Listen(":" + port))
}
