package db

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrUserNotFound is returned when no user matches a lookup. Callers
// check for it with errors.Is to tell "doesn't exist" apart from a real
// database failure.
var ErrUserNotFound = errors.New("user not found")

// ErrUsernameTaken and ErrEmailTaken are returned by CreateUser when
// another user already has that username or email (ignoring case).
var (
	ErrUsernameTaken = errors.New("username already taken")
	ErrEmailTaken    = errors.New("email already taken")
)

// uniqueViolation is the PostgreSQL error code for a broken UNIQUE rule.
const uniqueViolation = "23505"

// User is a row of the users table. PasswordHash is tagged json:"-" so
// it can never end up in an API response by accident.
type User struct {
	ID           int64  `json:"id"`
	Username     string `json:"username"`
	Email        string `json:"email"`
	PasswordHash string `json:"-"`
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

// CreateUser inserts a user and returns it with its new ID.
func CreateUser(ctx context.Context, username, email, passwordHash string) (User, error) {
	user := User{Username: username, Email: email, PasswordHash: passwordHash}
	query := `INSERT INTO users (username, email, password_hash) VALUES ($1, $2, $3) RETURNING id`
	err := DB.QueryRow(ctx, query, username, email, passwordHash).Scan(&user.ID)

	// Let the database enforce uniqueness, then translate its error. A
	// SELECT before the INSERT would race with a simultaneous signup.
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
		switch pgErr.ConstraintName { // index names from migration 00002
		case "users_username_lower_key":
			return User{}, ErrUsernameTaken
		case "users_email_lower_key":
			return User{}, ErrEmailTaken
		}
	}
	if err != nil {
		return User{}, fmt.Errorf("insert user: %w", err)
	}
	return user, nil
}

// GetUserByUsername ignores case ("alice" finds "Alice"). It returns
// ErrUserNotFound if there is no such user.
func GetUserByUsername(ctx context.Context, username string) (User, error) {
	var user User
	// lower(username) matches the unique index, so this is an index lookup.
	query := `SELECT id, username, email, password_hash FROM users WHERE lower(username) = lower($1)`
	err := DB.QueryRow(ctx, query, username).Scan(&user.ID, &user.Username, &user.Email, &user.PasswordHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrUserNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("get user by username: %w", err)
	}
	return user, nil
}

// GetUserByID returns ErrUserNotFound if there is no such user.
func GetUserByID(ctx context.Context, id int64) (User, error) {
	var user User
	query := `SELECT id, username, email, password_hash FROM users WHERE id = $1`
	err := DB.QueryRow(ctx, query, id).Scan(&user.ID, &user.Username, &user.Email, &user.PasswordHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrUserNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("get user by id: %w", err)
	}
	return user, nil
}
