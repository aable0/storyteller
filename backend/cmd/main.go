package main

import (
	"log"
	"storyteller/config"
	"storyteller/internal/db"
	"storyteller/routes"

	"github.com/gofiber/fiber/v2"
)

// TODO: check the docs of "log"

func main() {
  
  // Load environment variables
  if err := config.LoadEnvVariables(); err != nil {
    log.Fatal("Failed to load .env", err)
  }

  // Connect to the database
  if err:= db.Connect(); err != nil{
    log.Fatal("Failed to connect to the database",err)
  }
  defer db.DB.Close()

  // Initilaze the app
  app := fiber.New()

  // Setup routes
  routes.Setup(app)

  log.Fatal(app.Listen(":3000"))
}
