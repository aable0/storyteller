package db

import (
	"context"
	"log"
	"storyteller/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

var DB *pgxpool.Pool

// TODO: pool config, wt? is the "context" 

func Connect() error {
	connString := config.GetPostgresConnectionString()

	pool, err := pgxpool.New(context.Background(), connString)

	if err != nil {
		return err
	}

  // Set the global variable
	DB = pool
	log.Println("Connected to Database Successfuly!")
	return nil
}
