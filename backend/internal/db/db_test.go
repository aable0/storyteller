package db_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"storyteller/internal/db"
	"storyteller/internal/testdb"
)

func TestGetUserByUsernameNotFound(t *testing.T) {
	testdb.Setup(t)

	_, err := db.GetUserByUsername(context.Background(), testdb.UniqueName("nobody"))
	if !errors.Is(err, db.ErrUserNotFound) {
		t.Fatalf("got error %v, want ErrUserNotFound", err)
	}
}

func TestCreateThenGetUser(t *testing.T) {
	testdb.Setup(t)
	ctx := context.Background()
	name := testdb.UniqueName("alice")

	created, err := db.CreateUser(ctx, name, name+"@example.com", "hash")
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	if created.ID == 0 {
		t.Error("CreateUser didn't return an ID")
	}

	got, err := db.GetUserByUsername(ctx, name)
	if err != nil {
		t.Fatalf("GetUserByUsername: %v", err)
	}
	if got != created {
		t.Errorf("got %+v, want %+v", got, created)
	}
}

func TestCreateUserDuplicateUsername(t *testing.T) {
	testdb.Setup(t)
	ctx := context.Background()
	name := testdb.UniqueName("dup")

	if _, err := db.CreateUser(ctx, name, name+"@example.com", "hash"); err != nil {
		t.Fatalf("first CreateUser: %v", err)
	}
	// Uniqueness ignores case.
	if _, err := db.CreateUser(ctx, strings.ToUpper(name), name+"-2@example.com", "hash"); !errors.Is(err, db.ErrUsernameTaken) {
		t.Fatalf("same username in upper case: got %v, want ErrUsernameTaken", err)
	}
}

func TestCreateUserDuplicateEmail(t *testing.T) {
	testdb.Setup(t)
	ctx := context.Background()
	name := testdb.UniqueName("dupmail")

	if _, err := db.CreateUser(ctx, name, name+"@example.com", "hash"); err != nil {
		t.Fatalf("first CreateUser: %v", err)
	}
	if _, err := db.CreateUser(ctx, name+"_2", strings.ToUpper(name)+"@EXAMPLE.COM", "hash"); !errors.Is(err, db.ErrEmailTaken) {
		t.Fatalf("same email in upper case: got %v, want ErrEmailTaken", err)
	}
}

func TestGetUserByUsernameIgnoresCase(t *testing.T) {
	testdb.Setup(t)
	ctx := context.Background()
	name := testdb.UniqueName("Erin")

	created, err := db.CreateUser(ctx, name, name+"@example.com", "hash")
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	got, err := db.GetUserByUsername(ctx, strings.ToLower(name))
	if err != nil {
		t.Fatalf("GetUserByUsername: %v", err)
	}
	if got.ID != created.ID || got.Username != name {
		t.Errorf("got %+v, want ID %d with the original case %q", got, created.ID, name)
	}
}

func TestGetUserByID(t *testing.T) {
	testdb.Setup(t)
	ctx := context.Background()
	name := testdb.UniqueName("carol")

	created, err := db.CreateUser(ctx, name, name+"@example.com", "hash")
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	got, err := db.GetUserByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetUserByID: %v", err)
	}
	if got != created {
		t.Errorf("got %+v, want %+v", got, created)
	}

	// IDs start at 1, so -1 never exists.
	if _, err := db.GetUserByID(ctx, -1); !errors.Is(err, db.ErrUserNotFound) {
		t.Errorf("unknown ID: got %v, want ErrUserNotFound", err)
	}
}
