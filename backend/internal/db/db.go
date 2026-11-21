package db

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx"

	"github.com/jackc/pgx/v5/pgxpool"
)

type User struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

var DB *pgxpool.Pool

// Connect opens the connection pool and stores it in DB.
func Connect(databaseURL string) error {
	pool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		return err
	}

	// pgxpool.New doesn't open a connection yet, so ping to find out now
	// (and not on the first request) if the database is unreachable.
	if err := pool.Ping(context.Background()); err != nil {
		pool.Close()
		return err
	}

	// Set the global variable
	DB = pool
	log.Println("Connected to the database")
	return nil
}

func CreateUser(user User) error {
	query := `INSERT INTO users (username, email, password_hash) VALUES ($1, $2, $3)`
	if _, err := DB.Exec(context.Background(), query, user.Username, user.Email, user.Password); err != nil {
		fmt.Println(err)
		return err
	}
	return nil
}

func GetUSerbyUsername(usernameLogin string) (User, error) {
	var user User

	query := `SELECT username, email, password_hash FROM users WHERE username=$1`
	row := DB.QueryRow(context.Background(), query, usernameLogin)
	if err := row.Scan(&user.Username, &user.Email, &user.Password); err != nil {
		if err == pgx.ErrNoRows {
			return user, fmt.Errorf("no user found with username %s", usernameLogin)
		}
		return user, fmt.Errorf("error fetching user: %v", err)
	}
	return user, nil
}
