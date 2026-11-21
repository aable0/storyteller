package main

import (
	"context"
	"log"
	"storyteller/config"
	"storyteller/internal/db"
	"storyteller/routes"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

// TODO: check the docs of "log"

func main() {

	// Load environment variables
	if err := config.LoadEnvVariables(); err != nil {
		log.Fatal("Failed to load .env", err)
	}

	// Connect to the database
	if err := db.Connect(); err != nil {
		log.Fatal("Failed to connect to the database", err)
	}
	defer db.DB.Close()

	// Bring the schema up to date before serving requests
	if err := db.Migrate(context.Background(), db.DB); err != nil {
		log.Fatal("Failed to apply database migrations: ", err)
	}

	// Initilaze the app
	app := fiber.New()

	// Middlewares
	// TODO: get origins from .env
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "http://localhost:5173, http://localhost:3000",
		AllowHeaders:     "Origin, Content-Type, Accept",
		AllowCredentials: true,
	}))

	// Setup routes
	routes.Setup(app)

	log.Fatal(app.Listen(":3000"))
}
