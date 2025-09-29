package file

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"os"
	"testing"
	"time"

	fentity "github.com/SiyovushAbdulloev/gopher_keeper/internal/entity/file"
	customError "github.com/SiyovushAbdulloev/gopher_keeper/pkg/error"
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
		_, _ = os.Stderr.WriteString("cannot connect to postgres: " + err.Error() + "\n")
		os.Exit(1)
	}
	defer pg.Close()

	if err := ensureSchema(); err != nil {
		_, _ = os.Stderr.WriteString("failed to prepare schema: " + err.Error() + "\n")
		os.Exit(1)
	}

	repo = New(pg)

	code := m.Run()
	os.Exit(code)
}

func ensureSchema() error {
	ddl := `
CREATE TABLE IF NOT EXISTS users (
  id         SERIAL PRIMARY KEY,
  username   TEXT NOT NULL UNIQUE,
  password   TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS files (
  id         SERIAL PRIMARY KEY,
  user_id    INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  name       TEXT NOT NULL,
  size       BIGINT NOT NULL CHECK (size >= 0),
  sha256     BYTEA,
  content    BYTEA,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
`
	_, err := pg.Pool.Exec(ctx, ddl)
	return err
}

func truncateAll(t *testing.T) {
	t.Helper()
	_, err := pg.Pool.Exec(ctx, `
TRUNCATE TABLE files RESTART IDENTITY CASCADE;
TRUNCATE TABLE users RESTART IDENTITY CASCADE;
`)
	if err != nil {
		t.Fatalf("truncate failed: %v", err)
	}
}

func insertUser(t *testing.T, username string) int64 {
	t.Helper()
	var id int64
	if err := pg.Pool.QueryRow(ctx,
		`INSERT INTO users(username,password) VALUES($1,$2) RETURNING id`,
		username, "hash",
	).Scan(&id); err != nil {
		t.Fatalf("insertUser: %v", err)
	}
	return id
}

func TestCreateAndGet_Success(t *testing.T) {
	truncateAll(t)
	uid := insertUser(t, "alice")

	content := []byte("hello world")
	sum := sha256.Sum256(content)

	id, err := repo.Create(&fentity.File{
		UserID:  uid,
		Name:    "hello.txt",
		Size:    int64(len(content)),
		SHA256:  sum[:],
		Content: content,
	})
	if err != nil {
		t.Fatalf("Create error: %v", err)
	}
	if id == 0 {
		t.Fatalf("expected non-zero id")
	}

	got, err := repo.Get(uid, id)
	if err != nil {
		t.Fatalf("Get error: %v", err)
	}
	if got.ID != id || got.UserID != uid {
		t.Fatalf("id/user mismatch: %+v", got)
	}
	if got.Name != "hello.txt" || got.Size != int64(len(content)) {
		t.Fatalf("name/size mismatch: %+v", got)
	}
	if !bytes.Equal(got.SHA256, sum[:]) {
		t.Fatalf("sha256 mismatch")
	}
	if !bytes.Equal(got.Content, content) {
		t.Fatalf("content mismatch: %q", string(got.Content))
	}
	if got.CreatedAt.IsZero() {
		t.Fatalf("created_at must be set")
	}
}

func TestGet_NotFound(t *testing.T) {
	truncateAll(t)
	uid := insertUser(t, "bob")

	_, err := repo.Get(uid, 9999)
	if err == nil || !errors.Is(err, customError.ErrNotFoundEntity) {
		t.Fatalf("expected ErrNotFoundEntity, got %v", err)
	}
}

func TestDelete_Success_ThenNotFound(t *testing.T) {
	truncateAll(t)
	uid := insertUser(t, "carol")

	id, err := repo.Create(&fentity.File{
		UserID:  uid,
		Name:    "doc.pdf",
		Size:    3,
		Content: []byte{1, 2, 3},
	})
	if err != nil {
		t.Fatalf("Create error: %v", err)
	}

	// Удаляем
	if err := repo.Delete(uid, id); err != nil {
		t.Fatalf("Delete error: %v", err)
	}

	// Повторный Delete -> not found
	if err := repo.Delete(uid, id); err == nil || !errors.Is(err, customError.ErrNotFoundEntity) {
		t.Fatalf("expected ErrNotFoundEntity on second delete, got %v", err)
	}

	// Get -> not found
	if _, err := repo.Get(uid, id); err == nil || !errors.Is(err, customError.ErrNotFoundEntity) {
		t.Fatalf("expected ErrNotFoundEntity after delete, got %v", err)
	}
}

func TestIsolation_ByUser(t *testing.T) {
	truncateAll(t)
	owner := insertUser(t, "owner")
	other := insertUser(t, "mallory")

	id, err := repo.Create(&fentity.File{
		UserID:  owner,
		Name:    "secret.bin",
		Size:    2,
		Content: []byte{0xAA, 0xBB},
	})
	if err != nil {
		t.Fatalf("Create error: %v", err)
	}

	// Чужой пользователь не видит файл
	if _, err := repo.Get(other, id); err == nil || !errors.Is(err, customError.ErrNotFoundEntity) {
		t.Fatalf("expected not found for other user, got %v", err)
	}
	// И удалить не может
	if err := repo.Delete(other, id); err == nil || !errors.Is(err, customError.ErrNotFoundEntity) {
		t.Fatalf("expected not found on delete by other user, got %v", err)
	}

	// Владелец по-прежнему видит
	if f, err := repo.Get(owner, id); err != nil || f == nil || f.Name != "secret.bin" {
		t.Fatalf("owner Get failed: %v, f=%+v", err, f)
	}
}

func TestPing(t *testing.T) {
	if err := pg.Pool.Ping(ctx); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("ping: %v", err)
	}
}
