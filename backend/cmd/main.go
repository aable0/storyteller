package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"storyteller/config"
	"storyteller/internal/db"
	"storyteller/internal/live"
	"storyteller/internal/push"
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

	// One hub for the whole server: it passes live updates from the
	// request that changed a story to every open tab that should hear.
	// The push service sends notifications to phones (off without VAPID
	// keys).
	pusher := push.New(cfg, nil)
	if !cfg.PushEnabled() {
		log.Println("Push notifications are off (no VAPID keys)")
	}
	app := routes.NewApp(cfg, live.NewHub(), pusher)

	// Stop cleanly on Ctrl+C or `docker stop` (SIGTERM, e.g. during a
	// deploy): stop taking requests, then let the push notifications
	// already on their way finish, so a turn written just before a
	// deploy still reaches the next player.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	listenErr := make(chan error, 1)
	go func() { listenErr <- app.Listen(":" + cfg.Port) }()

	select {
	case err := <-listenErr:
		log.Printf("Server stopped: %v", err)
		db.DB.Close()
		os.Exit(1)
	case <-stop:
	}

	log.Println("Shutting down")
	// Open live-update streams never finish by themselves, so don't wait
	// for them for long; the tabs reconnect to the new server.
	if err := app.ShutdownWithTimeout(shutdownTimeout); err != nil {
		log.Printf("Shutdown: %v", err)
	}
	pusher.Wait() // at most push's 30 s send timeout
	log.Println("Stopped")
}

// shutdownTimeout is how long open requests get to finish on shutdown.
const shutdownTimeout = 5 * time.Second
