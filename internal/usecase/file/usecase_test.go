package file

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"testing"

	fentity "github.com/SiyovushAbdulloev/gopher_keeper/internal/entity/file"
	customError "github.com/SiyovushAbdulloev/gopher_keeper/pkg/error"
)

type mockRepo struct {
	CreateFn func(*fentity.File) (int64, error)
	GetFn    func(userID, id int64) (*fentity.File, error)
	DeleteFn func(userID, id int64) error

	calls struct {
		Create int
		Get    int
		Delete int
	}
	last struct {
		CreateArg *fentity.File
	}
}

func (m *mockRepo) Create(f *fentity.File) (int64, error) {
	m.calls.Create++
	m.last.CreateArg = f
	if m.CreateFn != nil {
		return m.CreateFn(f)
	}
	return 0, nil
}
func (m *mockRepo) Get(userID, id int64) (*fentity.File, error) {
	m.calls.Get++
	if m.GetFn != nil {
		return m.GetFn(userID, id)
	}
	return nil, nil
}
func (m *mockRepo) Delete(userID, id int64) error {
	m.calls.Delete++
	if m.DeleteFn != nil {
		return m.DeleteFn(userID, id)
	}
	return nil
}

func TestCreate_Success(t *testing.T) {
	m := &mockRepo{
		CreateFn: func(f *fentity.File) (int64, error) { return 101, nil },
	}
	uc := New(m, 10<<20)

	content := []byte("hello world")
	out, err := uc.Create(7, "hello.txt", content)
	if err != nil {
		t.Fatalf("Create error: %v", err)
	}
	if out.ID != 101 || out.Name != "hello.txt" || out.Size != int64(len(content)) {
		t.Fatalf("output mismatch: %+v", out)
	}
	sum := sha256.Sum256(content)
	if !bytes.Equal(out.SHA256, sum[:]) {
		t.Fatalf("sha256 mismatch")
	}

	if m.calls.Create != 1 {
		t.Fatalf("repo.Create calls=%d", m.calls.Create)
	}
	arg := m.last.CreateArg
	if arg == nil || arg.UserID != 7 || arg.Name != "hello.txt" || arg.Size != int64(len(content)) {
		t.Fatalf("Create arg mismatch: %+v", arg)
	}
	if !bytes.Equal(arg.SHA256, sum[:]) || !bytes.Equal(arg.Content, content) {
		t.Fatalf("Create arg content/hash mismatch")
	}
}

func TestCreate_InvalidInput(t *testing.T) {
	m := &mockRepo{}
	uc := New(m, 1024)

	_, err := uc.Create(0, "n", []byte{1})
	if err == nil || !errors.Is(err, customError.ErrInvalidValue) {
		t.Fatalf("want ErrInvalidValue for userID=0, got %v", err)
	}
	_, err = uc.Create(1, "", []byte{1})
	if err == nil || !errors.Is(err, customError.ErrInvalidValue) {
		t.Fatalf("want ErrInvalidValue for empty name, got %v", err)
	}
	_, err = uc.Create(1, "n", nil)
	if err == nil || !errors.Is(err, customError.ErrInvalidValue) {
		t.Fatalf("want ErrInvalidValue for empty content, got %v", err)
	}
	if m.calls.Create != 0 {
		t.Fatalf("repo.Create must not be called on invalid input")
	}
}

func TestCreate_TooLarge(t *testing.T) {
	m := &mockRepo{}
	uc := New(m, 4)

	_, err := uc.Create(1, "big.bin", []byte{1, 2, 3, 4, 5})
	if err == nil || err.Error() != "file too large" {
		t.Fatalf("want 'file too large', got %v", err)
	}
	if m.calls.Create != 0 {
		t.Fatalf("repo.Create must not be called")
	}
}

func TestCreate_RepoError(t *testing.T) {
	m := &mockRepo{
		CreateFn: func(*fentity.File) (int64, error) { return 0, errors.New("db down") },
	}
	uc := New(m, 1024)

	_, err := uc.Create(1, "a.txt", []byte("x"))
	if err == nil || err.Error() != "db down" {
		t.Fatalf("want repo error, got %v", err)
	}
	if m.calls.Create != 1 {
		t.Fatalf("repo.Create calls=%d", m.calls.Create)
	}
}

func TestGet_Delegates(t *testing.T) {
	want := &fentity.File{ID: 9, UserID: 3, Name: "a.txt", Size: 1, Content: []byte("a")}
	m := &mockRepo{
		GetFn: func(userID, id int64) (*fentity.File, error) {
			if userID != 3 || id != 9 {
				return nil, errors.New("bad args")
			}
			return want, nil
		},
	}
	uc := New(m, 1024)

	got, err := uc.Get(3, 9)
	if err != nil {
		t.Fatalf("Get error: %v", err)
	}
	if got != want {
		t.Fatalf("ptr mismatch: got %+v want %+v", got, want)
	}
	if m.calls.Get != 1 {
		t.Fatalf("repo.Get calls=%d", m.calls.Get)
	}
}

func TestDelete_Delegates(t *testing.T) {
	m := &mockRepo{
		DeleteFn: func(userID, id int64) error {
			if userID != 5 || id != 11 {
				return errors.New("bad args")
			}
			return nil
		},
	}
	uc := New(m, 1024)

	if err := uc.Delete(5, 11); err != nil {
		t.Fatalf("Delete error: %v", err)
	}
	if m.calls.Delete != 1 {
		t.Fatalf("repo.Delete calls=%d", m.calls.Delete)
	}
}
