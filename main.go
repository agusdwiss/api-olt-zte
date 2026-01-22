package main

import (
	"jetee/database"
	"jetee/handlers"
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

func main() {
	database.ConnectDB()

	loadEnv := godotenv.Load()
	if loadEnv != nil {
		log.Fatal("Error loading .env file")
	}
	port := os.Getenv("portAPI")

	app := fiber.New()

	api := app.Group("/api")
	api.Get("/olt", handlers.GetOLT)
	api.Post("/olt", handlers.AddOLT)
	api.Delete("/olt/:id", handlers.DeleteOLT)

	app.Listen(":" + port)
}
