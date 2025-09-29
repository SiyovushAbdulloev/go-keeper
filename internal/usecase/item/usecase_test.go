package item

import (
	"errors"
	"testing"
	"time"

	it "github.com/SiyovushAbdulloev/gopher_keeper/internal/entity/item"
	"github.com/SiyovushAbdulloev/gopher_keeper/internal/repository"
	customError "github.com/SiyovushAbdulloev/gopher_keeper/pkg/error"
)

type mockRepo struct {
	CreateFn     func(*it.Item) (int64, error)
	GetByIDFn    func(userID, id int64) (*it.Item, error)
	ListFn       func(userID int64, ty *it.ItemType, q string, page, limit int) ([]it.Item, error)
	UpdateFn     func(userID, id int64, upd *it.Item) error
	SoftDeleteFn func(userID, id int64) error

	calls struct {
		Create     int
		GetByID    int
		List       int
		Update     int
		SoftDelete int
	}
	last struct {
		CreateArg *it.Item
		UpdateArg *it.Item
	}
}

var _ repository.ItemsRepository = (*mockRepo)(nil)

func (m *mockRepo) Create(in *it.Item) (int64, error) {
	m.calls.Create++
	m.last.CreateArg = in
	if m.CreateFn != nil {
		return m.CreateFn(in)
	}
	return 0, nil
}
func (m *mockRepo) GetByID(userID, id int64) (*it.Item, error) {
	m.calls.GetByID++
	if m.GetByIDFn != nil {
		return m.GetByIDFn(userID, id)
	}
	return nil, nil
}
func (m *mockRepo) List(userID int64, ty *it.ItemType, q string, page, limit int) ([]it.Item, error) {
	m.calls.List++
	if m.ListFn != nil {
		return m.ListFn(userID, ty, q, page, limit)
	}
	return nil, nil
}
func (m *mockRepo) Update(userID, id int64, upd *it.Item) error {
	m.calls.Update++
	m.last.UpdateArg = upd
	if m.UpdateFn != nil {
		return m.UpdateFn(userID, id, upd)
	}
	return nil
}
func (m *mockRepo) SoftDelete(userID, id int64) error {
	m.calls.SoftDelete++
	if m.SoftDeleteFn != nil {
		return m.SoftDeleteFn(userID, id)
	}
	return nil
}

func TestCreate_Login_Success(t *testing.T) {
	m := &mockRepo{
		CreateFn: func(in *it.Item) (int64, error) { return 100, nil },
	}
	uc := New(m)

	id, err := uc.Create(7, CreateInput{
		Type:  it.ItemLogin,
		Title: "GitHub",
		Meta:  map[string]any{"site": "github.com"},
		Data:  map[string]any{"login": "me", "password": "secret"},
	})
	if err != nil {
		t.Fatalf("Create error: %v", err)
	}
	if id != 100 {
		t.Fatalf("id mismatch: %d", id)
	}

	arg := m.last.CreateArg
	if arg == nil || arg.UserID != 7 || arg.Type != it.ItemLogin || arg.Title != "GitHub" {
		t.Fatalf("Create arg mismatch: %+v", arg)
	}
	if arg.Revision != 1 {
		t.Fatalf("expected revision 1, got %d", arg.Revision)
	}
	if arg.FileID != nil {
		t.Fatalf("login must not have file_id")
	}
}

func TestCreate_Login_MissingData_Invalid(t *testing.T) {
	m := &mockRepo{}
	uc := New(m)

	_, err := uc.Create(1, CreateInput{
		Type:  it.ItemLogin,
		Title: "acc",
		Meta:  map[string]any{},
		Data:  map[string]any{"login": "me"},
	})
	if err == nil || !errors.Is(err, customError.ErrInvalidValue) {
		t.Fatalf("expected ErrInvalidValue, got %v", err)
	}
	if m.calls.Create != 0 {
		t.Fatalf("repo.Create must not be called on invalid input")
	}
}

func TestCreate_Text_Success(t *testing.T) {
	m := &mockRepo{
		CreateFn: func(in *it.Item) (int64, error) { return 55, nil },
	}
	uc := New(m)

	id, err := uc.Create(2, CreateInput{
		Type:  it.ItemText,
		Title: "Note",
		Meta:  map[string]any{"project": "keeper"},
		Data:  map[string]any{"content": "hello"},
	})
	if err != nil {
		t.Fatalf("Create(text) error: %v", err)
	}
	if id != 55 {
		t.Fatalf("id mismatch: %d", id)
	}
}

func TestCreate_Card_Success(t *testing.T) {
	m := &mockRepo{
		CreateFn: func(in *it.Item) (int64, error) { return 77, nil },
	}
	uc := New(m)

	year := time.Now().Year() + 1
	id, err := uc.Create(3, CreateInput{
		Type:  it.ItemCard,
		Title: "Visa",
		Meta:  map[string]any{"bank": "ACME"},
		Data: map[string]any{
			"number":    "4111111111111111",
			"exp_month": 12,
			"exp_year":  year,
			"holder":    "S A",
		},
	})
	if err != nil {
		t.Fatalf("Create(card) error: %v", err)
	}
	if id != 77 {
		t.Fatalf("id mismatch: %d", id)
	}
}

func TestCreate_Card_InvalidLuhn(t *testing.T) {
	m := &mockRepo{}
	uc := New(m)

	_, err := uc.Create(4, CreateInput{
		Type:  it.ItemCard,
		Title: "BadCard",
		Meta:  map[string]any{},
		Data: map[string]any{
			"number":    "4111111111111112",
			"exp_month": 12,
			"exp_year":  time.Now().Year() + 1,
		},
	})
	if err == nil || !errors.Is(err, customError.ErrInvalidValue) {
		t.Fatalf("expected ErrInvalidValue, got %v", err)
	}
	if m.calls.Create != 0 {
		t.Fatalf("repo.Create must not be called")
	}
}

func TestCreate_Binary_MissingFileID_Invalid(t *testing.T) {
	m := &mockRepo{}
	uc := New(m)

	_, err := uc.Create(5, CreateInput{
		Type:  it.ItemBinary,
		Title: "doc.pdf",
		Meta:  map[string]any{},
	})
	if err == nil || !errors.Is(err, customError.ErrInvalidValue) {
		t.Fatalf("expected ErrInvalidValue, got %v", err)
	}
	if m.calls.Create != 0 {
		t.Fatalf("repo.Create must not be called")
	}
}

func TestCreate_Binary_WithFileID_Success(t *testing.T) {
	m := &mockRepo{
		CreateFn: func(in *it.Item) (int64, error) { return 88, nil },
	}
	uc := New(m)
	fid := int64(123)

	id, err := uc.Create(6, CreateInput{
		Type:   it.ItemBinary,
		Title:  "doc.pdf",
		Meta:   map[string]any{"tag": "docs"},
		FileID: &fid,
	})
	if err != nil {
		t.Fatalf("Create(binary) error: %v", err)
	}
	if id != 88 {
		t.Fatalf("id mismatch: %d", id)
	}
	if m.last.CreateArg == nil || m.last.CreateArg.FileID == nil || *m.last.CreateArg.FileID != fid {
		t.Fatalf("file_id not passed into repo: %+v", m.last.CreateArg)
	}
}

func TestUpdate_Success(t *testing.T) {
	m := &mockRepo{
		UpdateFn: func(userID, id int64, upd *it.Item) error {
			if userID != 10 || id != 200 {
				return errors.New("bad ids")
			}
			if upd.Title != "New title" || upd.Meta["note"] != "x" {
				return errors.New("bad update payload")
			}
			return nil
		},
	}
	uc := New(m)

	err := uc.Update(10, 200, UpdateInput{
		Title: "New title",
		Meta:  map[string]any{"note": "x"},
		Data:  map[string]any{"content": "y"},
	})
	if err != nil {
		t.Fatalf("Update error: %v", err)
	}
	if m.calls.Update != 1 {
		t.Fatalf("repo.Update must be called once, got %d", m.calls.Update)
	}
}

func TestUpdate_Invalid_Title(t *testing.T) {
	m := &mockRepo{}
	uc := New(m)

	err := uc.Update(1, 2, UpdateInput{
		Title: "",
		Meta:  map[string]any{},
	})
	if err == nil || !errors.Is(err, customError.ErrInvalidValue) {
		t.Fatalf("expected ErrInvalidValue, got %v", err)
	}
	if m.calls.Update != 0 {
		t.Fatalf("repo.Update must NOT be called")
	}
}

func TestUpdate_Invalid_CardFields(t *testing.T) {
	m := &mockRepo{}
	uc := New(m)

	err := uc.Update(1, 2, UpdateInput{
		Title: "card",
		Meta:  map[string]any{},
		Data:  map[string]any{"exp_month": 13},
	})
	if err == nil || !errors.Is(err, customError.ErrInvalidValue) {
		t.Fatalf("expected ErrInvalidValue for exp_month, got %v", err)
	}

	err = uc.Update(1, 2, UpdateInput{
		Title: "card",
		Meta:  map[string]any{},
		Data:  map[string]any{"exp_year": time.Now().Year() - 1},
	})
	if err == nil || !errors.Is(err, customError.ErrInvalidValue) {
		t.Fatalf("expected ErrInvalidValue for exp_year, got %v", err)
	}

	err = uc.Update(1, 2, UpdateInput{
		Title: "card",
		Meta:  map[string]any{},
		Data:  map[string]any{"number": "123456"},
	})
	if err == nil || !errors.Is(err, customError.ErrInvalidValue) {
		t.Fatalf("expected ErrInvalidValue for number, got %v", err)
	}
}

func TestGetByID_Delegates(t *testing.T) {
	want := &it.Item{ID: 9, UserID: 3, Title: "note"}
	m := &mockRepo{
		GetByIDFn: func(userID, id int64) (*it.Item, error) {
			if userID != 3 || id != 9 {
				return nil, errors.New("bad ids")
			}
			return want, nil
		},
	}
	uc := New(m)

	got, err := uc.GetByID(3, 9)
	if err != nil {
		t.Fatalf("GetByID error: %v", err)
	}
	if got != want {
		t.Fatalf("ptr mismatch: got %+v, want %+v", got, want)
	}
	if m.calls.GetByID != 1 {
		t.Fatalf("repo.GetByID calls: %d", m.calls.GetByID)
	}
}

func TestList_Delegates(t *testing.T) {
	ty := it.ItemLogin
	m := &mockRepo{
		ListFn: func(userID int64, t *it.ItemType, q string, page, limit int) ([]it.Item, error) {
			if userID != 5 || t == nil || *t != it.ItemLogin || q != "git" || page != 2 || limit != 10 {
				return nil, errors.New("bad list args")
			}
			return []it.Item{{ID: 1, UserID: 5, Type: it.ItemLogin}}, nil
		},
	}
	uc := New(m)

	got, err := uc.List(5, &ty, "git", 2, 10)
	if err != nil {
		t.Fatalf("List error: %v", err)
	}
	if len(got) != 1 || got[0].Type != it.ItemLogin {
		t.Fatalf("unexpected list result: %+v", got)
	}
	if m.calls.List != 1 {
		t.Fatalf("repo.List calls: %d", m.calls.List)
	}
}

func TestDelete_Delegates(t *testing.T) {
	m := &mockRepo{
		SoftDeleteFn: func(userID, id int64) error {
			if userID != 8 || id != 1000 {
				return errors.New("bad ids")
			}
			return nil
		},
	}
	uc := New(m)

	if err := uc.Delete(8, 1000); err != nil {
		t.Fatalf("Delete error: %v", err)
	}
	if m.calls.SoftDelete != 1 {
		t.Fatalf("repo.SoftDelete calls: %d", m.calls.SoftDelete)
	}
}
