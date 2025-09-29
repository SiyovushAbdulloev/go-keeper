package item

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	it "github.com/SiyovushAbdulloev/gopher_keeper/internal/entity/item"
	customError "github.com/SiyovushAbdulloev/gopher_keeper/pkg/error"
	pgpkg "github.com/SiyovushAbdulloev/gopher_keeper/pkg/postgres"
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
DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'item_type') THEN
    CREATE TYPE item_type AS ENUM ('login','text','card','binary');
  END IF;
END$$;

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

CREATE TABLE IF NOT EXISTS items (
  id         SERIAL PRIMARY KEY,
  user_id    INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  type       item_type NOT NULL,
  title      TEXT NOT NULL,
  meta       JSONB NOT NULL DEFAULT '{}'::jsonb,
  data       JSONB,
  file_id    INT,
  revision   BIGINT NOT NULL DEFAULT 1,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  deleted_at TIMESTAMPTZ,
  CONSTRAINT items_file_fk FOREIGN KEY (file_id) REFERENCES files(id) ON DELETE CASCADE,
  CONSTRAINT items_binary_ck CHECK (
    (type = 'binary' AND file_id IS NOT NULL) OR (type <> 'binary' AND file_id IS NULL)
  )
);

CREATE OR REPLACE FUNCTION set_updated_at() RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = now();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_items_updated_at ON items;
CREATE TRIGGER trg_items_updated_at BEFORE UPDATE ON items FOR EACH ROW EXECUTE FUNCTION set_updated_at();
`
	_, err := pg.Pool.Exec(ctx, ddl)
	return err
}

func truncateAll(t *testing.T) {
	t.Helper()
	_, err := pg.Pool.Exec(ctx, `
TRUNCATE TABLE items RESTART IDENTITY CASCADE;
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
	err := pg.Pool.QueryRow(ctx,
		`INSERT INTO users(username,password) VALUES($1,$2) RETURNING id`,
		username, "hash",
	).Scan(&id)
	if err != nil {
		t.Fatalf("insertUser: %v", err)
	}
	return id
}

func insertFile(t *testing.T, userID int64, name string, size int64) int64 {
	t.Helper()
	var id int64
	err := pg.Pool.QueryRow(ctx,
		`INSERT INTO files(user_id,name,size,content) VALUES($1,$2,$3,$4) RETURNING id`,
		userID, name, size, []byte("data"),
	).Scan(&id)
	if err != nil {
		t.Fatalf("insertFile: %v", err)
	}
	return id
}

func TestCreateAndGetByID_Login(t *testing.T) {
	truncateAll(t)
	uid := insertUser(t, "alice")

	in := &it.Item{
		UserID: uid,
		Type:   it.ItemLogin,
		Title:  "GitHub",
		Meta:   map[string]any{"site": "github.com"},
		Data:   map[string]any{"login": "alice", "password": "secret"},
	}
	id, err := repo.Create(in)
	if err != nil {
		t.Fatalf("Create error: %v", err)
	}
	if id == 0 {
		t.Fatalf("expected non-zero id")
	}

	got, err := repo.GetByID(uid, id)
	if err != nil {
		t.Fatalf("GetByID error: %v", err)
	}
	if got.ID != id || got.UserID != uid {
		t.Fatalf("id/user mismatch: got %+v", got)
	}
	if got.Type != it.ItemLogin {
		t.Fatalf("type mismatch: got %v", got.Type)
	}
	if got.Title != "GitHub" {
		t.Fatalf("title mismatch: %s", got.Title)
	}
	if got.Revision != 1 {
		t.Fatalf("revision want 1, got %d", got.Revision)
	}
	if got.DeletedAt != nil {
		t.Fatalf("deleted_at must be NULL")
	}
	// проверим meta/data декодирование
	if got.Meta["site"] != "github.com" {
		t.Fatalf("meta mismatch: %v", got.Meta)
	}
	if got.Data["login"] != "alice" {
		t.Fatalf("data mismatch: %v", got.Data)
	}
}

func TestCreate_BinaryWithoutFileID_Fails(t *testing.T) {
	truncateAll(t)
	uid := insertUser(t, "bob")

	// type=binary без file_id нарушает check constraint
	in := &it.Item{
		UserID: uid,
		Type:   it.ItemBinary,
		Title:  "doc.pdf",
		Meta:   map[string]any{"tag": "docs"},
		// FileID: nil
	}
	_, err := repo.Create(in)
	if err == nil {
		t.Fatalf("expected error for binary without file_id, got nil")
	}
}

func TestCreate_BinaryWithFileID_Success(t *testing.T) {
	truncateAll(t)
	uid := insertUser(t, "carol")
	fid := insertFile(t, uid, "doc.pdf", 100)

	in := &it.Item{
		UserID: uid,
		Type:   it.ItemBinary,
		Title:  "doc.pdf",
		Meta:   map[string]any{"tag": "docs"},
		FileID: &fid,
	}
	id, err := repo.Create(in)
	if err != nil {
		t.Fatalf("Create(binary) error: %v", err)
	}

	got, err := repo.GetByID(uid, id)
	if err != nil {
		t.Fatalf("GetByID error: %v", err)
	}
	if got.FileID == nil || *got.FileID != fid {
		t.Fatalf("file_id mismatch: %+v", got.FileID)
	}
}

func TestList_FiltersAndPaging(t *testing.T) {
	truncateAll(t)
	uid := insertUser(t, "dave")

	// создаём 3 логина и 1 text
	for i := 0; i < 3; i++ {
		title := "acc-" + []string{"A", "B", "C"}[i]
		_, err := repo.Create(&it.Item{
			UserID: uid,
			Type:   it.ItemLogin,
			Title:  title,
			Meta:   map[string]any{},
			Data:   map[string]any{"login": "u", "password": "p"},
		})
		if err != nil {
			t.Fatalf("create login #%d: %v", i, err)
		}
	}
	_, _ = repo.Create(&it.Item{
		UserID: uid,
		Type:   it.ItemText,
		Title:  "note",
		Meta:   map[string]any{},
		Data:   map[string]any{"content": "hello"},
	})

	// filter by type=login
	ty := it.ItemLogin
	items, err := repo.List(uid, &ty, "", 1, 10)
	if err != nil {
		t.Fatalf("List error: %v", err)
	}
	if len(items) != 3 {
		t.Fatalf("expected 3 login items, got %d", len(items))
	}

	// query by title (ILIKE)
	items, err = repo.List(uid, nil, "acc", 1, 10)
	if err != nil {
		t.Fatalf("List error: %v", err)
	}
	if len(items) != 3 {
		t.Fatalf("expected 3 by q=acc, got %d", len(items))
	}
	items, err = repo.List(uid, nil, "note", 1, 10)
	if err != nil {
		t.Fatalf("List error: %v", err)
	}
	if len(items) != 1 || items[0].Type != it.ItemText {
		t.Fatalf("expected single text item, got: %+v", items)
	}

	// paging: limit 2
	items, err = repo.List(uid, nil, "", 1, 2)
	if err != nil {
		t.Fatalf("List error: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 on page1, got %d", len(items))
	}
	items2, err := repo.List(uid, nil, "", 2, 2)
	if err != nil {
		t.Fatalf("List error: %v", err)
	}
	if len(items2) == 0 {
		t.Fatalf("expected non-empty page2")
	}
	// проверим, что нет дублей (по id)
	m := map[int64]bool{}
	for _, it := range items {
		m[it.ID] = true
	}
	for _, it := range items2 {
		if m[it.ID] {
			t.Fatalf("duplicate id across pages: %d", it.ID)
		}
	}
}

func TestUpdate_IncrementsRevisionAndUpdatesFields(t *testing.T) {
	truncateAll(t)
	uid := insertUser(t, "erin")

	id, err := repo.Create(&it.Item{
		UserID: uid,
		Type:   it.ItemLogin,
		Title:  "Yandex",
		Meta:   map[string]any{"site": "yandex.ru"},
		Data:   map[string]any{"login": "e", "password": "1"},
	})
	if err != nil {
		t.Fatalf("Create error: %v", err)
	}

	before, err := repo.GetByID(uid, id)
	if err != nil {
		t.Fatalf("GetByID before: %v", err)
	}
	// небольшая пауза, чтобы updated_at точно изменился
	time.Sleep(5 * time.Millisecond)

	err = repo.Update(uid, id, &it.Item{
		Title: "Yandex Mail",
		Meta:  map[string]any{"site": "mail.yandex.ru", "note": "2FA"},
		Data:  map[string]any{"login": "erin", "password": "strong"},
	})
	if err != nil {
		t.Fatalf("Update error: %v", err)
	}

	after, err := repo.GetByID(uid, id)
	if err != nil {
		t.Fatalf("GetByID after: %v", err)
	}
	if after.Revision != before.Revision+1 {
		t.Fatalf("revision not incremented: before=%d after=%d", before.Revision, after.Revision)
	}
	if after.Title != "Yandex Mail" {
		t.Fatalf("title not updated: %s", after.Title)
	}
	if after.Meta["note"] != "2FA" {
		t.Fatalf("meta not updated: %v", after.Meta)
	}
	if after.Data["login"] != "erin" {
		t.Fatalf("data not updated: %v", after.Data)
	}
	if !after.UpdatedAt.After(before.UpdatedAt) && !after.UpdatedAt.Equal(before.UpdatedAt) {
		t.Fatalf("updated_at not advanced")
	}
}

func TestUpdate_NotFoundByUserOrDeleted(t *testing.T) {
	truncateAll(t)
	owner := insertUser(t, "frank")
	other := insertUser(t, "mallory")

	id, err := repo.Create(&it.Item{
		UserID: owner,
		Type:   it.ItemText,
		Title:  "note",
		Meta:   map[string]any{},
		Data:   map[string]any{"content": "hi"},
	})
	if err != nil {
		t.Fatalf("Create error: %v", err)
	}

	// попытка обновить чужим user_id
	err = repo.Update(other, id, &it.Item{Title: "x", Meta: map[string]any{}, Data: map[string]any{}})
	if err == nil || err != customError.ErrNotFoundEntity {
		t.Fatalf("expected ErrNotFoundEntity for wrong user, got: %v", err)
	}

	// пометим удалённым и проверим Update
	if err := repo.SoftDelete(owner, id); err != nil {
		t.Fatalf("SoftDelete error: %v", err)
	}
	err = repo.Update(owner, id, &it.Item{Title: "xx", Meta: map[string]any{}, Data: map[string]any{}})
	if err == nil || err != customError.ErrNotFoundEntity {
		t.Fatalf("expected ErrNotFoundEntity for deleted item update, got: %v", err)
	}
}

func TestSoftDelete_HidesFromGetAndList(t *testing.T) {
	truncateAll(t)
	uid := insertUser(t, "grace")

	id, err := repo.Create(&it.Item{
		UserID: uid,
		Type:   it.ItemText,
		Title:  "to-remove",
		Meta:   map[string]any{},
		Data:   map[string]any{"content": "bye"},
	})
	if err != nil {
		t.Fatalf("Create error: %v", err)
	}

	if err := repo.SoftDelete(uid, id); err != nil {
		t.Fatalf("SoftDelete error: %v", err)
	}

	_, err = repo.GetByID(uid, id)
	if err == nil || err != customError.ErrNotFoundEntity {
		t.Fatalf("expected ErrNotFoundEntity from GetByID after delete, got: %v", err)
	}

	items, err := repo.List(uid, nil, "to-remove", 1, 10)
	if err != nil {
		t.Fatalf("List error: %v", err)
	}
	if len(items) != 0 {
		t.Fatalf("deleted item must not be listed, got %d", len(items))
	}
}

func TestGetByID_NotFound(t *testing.T) {
	truncateAll(t)
	uid := insertUser(t, "harry")

	_, err := repo.GetByID(uid, 9999)
	if err == nil || err != customError.ErrNotFoundEntity {
		t.Fatalf("expected ErrNotFoundEntity, got %v", err)
	}
}

// sanity: проверка корректной (де)сериализации JSONB meta/data
func TestJSONB_Marshalling(t *testing.T) {
	truncateAll(t)
	uid := insertUser(t, "ivy")

	meta := map[string]any{"tags": []any{"a", "b"}, "n": float64(1)}
	data := map[string]any{"login": "u", "password": "p", "extra": map[string]any{"k": "v"}}

	id, err := repo.Create(&it.Item{
		UserID: uid, Type: it.ItemLogin, Title: "acc", Meta: meta, Data: data,
	})
	if err != nil {
		t.Fatalf("Create error: %v", err)
	}
	got, err := repo.GetByID(uid, id)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}

	// сравнивать карты сложно из-за типов (float64 и т.д.), но базовые ключи проверим
	if _, ok := got.Meta["tags"]; !ok {
		t.Fatalf("meta.tags missing")
	}
	if _, ok := got.Data["extra"]; !ok {
		t.Fatalf("data.extra missing")
	}

	// убедимся, что json валиден
	if _, err := json.Marshal(got.Meta); err != nil {
		t.Fatalf("meta not marshalable: %v", err)
	}
	if _, err := json.Marshal(got.Data); err != nil {
		t.Fatalf("data not marshalable: %v", err)
	}
}

// быстрый smoke, что соединение живое
func TestPing(t *testing.T) {
	if err := pg.Pool.Ping(ctx); err != nil && err != pgx.ErrNoRows {
		t.Fatalf("ping: %v", err)
	}
}
