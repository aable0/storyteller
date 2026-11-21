package main

import (
	"context"
	"log"

	"storyteller/config"
	"storyteller/internal/db"
	"storyteller/routes"
)

func main() {
	// Read and validate settings first, so bad config stops the server
	// before it touches the database or accepts requests.
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Invalid configuration:\n%v", err)
	}

	// Connect to the database
	if err := db.Connect(cfg.DatabaseURL); err != nil {
		log.Fatal("Failed to connect to the database: ", err)
	}
	defer db.DB.Close()

	// Bring the schema up to date before serving requests
	if err := db.Migrate(context.Background(), db.DB); err != nil {
		log.Fatal("Failed to apply database migrations: ", err)
	}

	app := routes.NewApp(cfg)

	log.Fatal(app.Listen(":" + cfg.Port))
}
