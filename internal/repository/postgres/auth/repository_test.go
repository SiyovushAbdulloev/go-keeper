package auth

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	uentity "github.com/SiyovushAbdulloev/gopher_keeper/internal/entity/user"
	pgpkg "github.com/SiyovushAbdulloev/gopher_keeper/pkg/postgres"
	"github.com/jackc/pgx/v5"
)

var (
	pg   *pgpkg.Postgres
	repo *Repository
	ctx  context.Context
)

func TestMain(m *testing.M) {
	ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)

	dsn := os.Getenv("GK_TEST_PG_DSN")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@localhost:5432/keeper_test?sslmode=disable"
	}

	var err error
	pg, err = pgpkg.New(dsn)
	if err != nil {
		fmt.Fprintf(os.Stderr, "cannot connect to postgres: %v\n", err)
		os.Exit(1)
	}
	defer pg.Close()

	// минимальная схема под репозиторий
	schema := `
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    username TEXT NOT NULL UNIQUE,
    password TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);`
	if _, err := pg.Pool.Exec(ctx, schema); err != nil {
		fmt.Fprintf(os.Stderr, "failed to create schema: %v\n", err)
		os.Exit(1)
	}

	repo = New(pg)

	code := m.Run()
	os.Exit(code)
}

func truncateAll(t *testing.T) {
	t.Helper()
	_, err := pg.Pool.Exec(context.Background(), `
		TRUNCATE TABLE items, files, users RESTART IDENTITY CASCADE;
	`)
	if err != nil {
		t.Fatalf("truncate failed: %v", err)
	}
}

func TestRegister_Success(t *testing.T) {
	truncateAll(t)

	in := &uentity.User{
		Username: "alice",
		Password: "StrongP@ssw0rd!",
	}

	created, err := repo.Register(in)
	if err != nil {
		t.Fatalf("Register returned error: %v", err)
	}
	if created.ID == 0 {
		t.Fatalf("expected non-zero ID, got %d", created.ID)
	}
	// В Register ты возвращаешь исходную структуру без подмены пароля на хэш,
	// поэтому проверим хэш через чтение из БД:
	dbUser, err := repo.GetUserByUsername("alice")
	if err != nil {
		t.Fatalf("GetUserByUsername failed: %v", err)
	}
	if dbUser.Password == in.Password {
		t.Fatalf("expected stored password to be hashed (not equal to plaintext)")
	}
	if dbUser.Username != in.Username {
		t.Fatalf("username mismatch: got %q want %q", dbUser.Username, in.Username)
	}
}

func TestRegister_DuplicateUsername(t *testing.T) {
	truncateAll(t)

	_, err := repo.Register(&uentity.User{Username: "bob", Password: "p1"})
	if err != nil {
		t.Fatalf("first Register failed: %v", err)
	}
	_, err = repo.Register(&uentity.User{Username: "bob", Password: "p2"})
	if err == nil {
		t.Fatalf("expected unique violation on duplicate username, got nil")
	}
}

func TestGetUserByUsername_Found(t *testing.T) {
	truncateAll(t)

	in := &uentity.User{Username: "carol", Password: "secret"}
	if _, err := repo.Register(in); err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	got, err := repo.GetUserByUsername("carol")
	if err != nil {
		t.Fatalf("GetUserByUsername error: %v", err)
	}
	if got.Username != "carol" {
		t.Fatalf("username mismatch: got %q", got.Username)
	}
	if got.Password == "secret" {
		t.Fatalf("expected hashed password, got plaintext")
	}
	if got.ID == 0 {
		t.Fatalf("expected non-zero ID")
	}
}

func TestGetUserByUsername_NotFound(t *testing.T) {
	truncateAll(t)

	_, err := repo.GetUserByUsername("no-such-user")
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("expected pgx.ErrNoRows, got %v", err)
	}
}

func TestGetUserByID_Found(t *testing.T) {
	truncateAll(t)

	created, err := repo.Register(&uentity.User{Username: "dave", Password: "q"})
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	got, err := repo.GetUserByID(created.ID)
	if err != nil {
		t.Fatalf("GetUserByID error: %v", err)
	}
	if got.ID != created.ID {
		t.Fatalf("ID mismatch: got %d want %d", got.ID, created.ID)
	}
	if got.Username != "dave" {
		t.Fatalf("username mismatch: got %q", got.Username)
	}
	if got.Password == "q" {
		t.Fatalf("expected hashed password, got plaintext")
	}
}

func TestGetUserByID_NotFound(t *testing.T) {
	truncateAll(t)

	_, err := repo.GetUserByID(999999)
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
	// В твоей реализации вернётся pgx.ErrNoRows — можно проверить так:
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("expected pgx.ErrNoRows, got %v", err)
	}
}
