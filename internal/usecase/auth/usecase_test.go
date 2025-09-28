package auth

import (
	"errors"
	"testing"
	"time"

	uentity "github.com/SiyovushAbdulloev/gopher_keeper/internal/entity/user"
	"github.com/SiyovushAbdulloev/gopher_keeper/internal/repository"
	customError "github.com/SiyovushAbdulloev/gopher_keeper/pkg/error"
	"github.com/SiyovushAbdulloev/gopher_keeper/pkg/utils/hash"
)

// --- мок репозитория, реализующий repository.AuthRepository ---

type mockRepo struct {
	RegisterFn          func(*uentity.User) (*uentity.User, error)
	GetUserByUsernameFn func(string) (*uentity.User, error)
	GetUserByIDFn       func(int) (*uentity.User, error)
}

var _ repository.AuthRepository = (*mockRepo)(nil)

func (m *mockRepo) Register(u *uentity.User) (*uentity.User, error) {
	if m.RegisterFn != nil {
		return m.RegisterFn(u)
	}
	return nil, errors.New("Register not implemented")
}

func (m *mockRepo) GetUserByUsername(username string) (*uentity.User, error) {
	if m.GetUserByUsernameFn != nil {
		return m.GetUserByUsernameFn(username)
	}
	return nil, errors.New("GetUserByUsername not implemented")
}

func (m *mockRepo) GetUserByID(id int) (*uentity.User, error) {
	if m.GetUserByIDFn != nil {
		return m.GetUserByIDFn(id)
	}
	return nil, errors.New("GetUserByID not implemented")
}

// -------------------- ТЕСТЫ --------------------

func TestUseCase_Register_Success(t *testing.T) {
	m := &mockRepo{
		RegisterFn: func(u *uentity.User) (*uentity.User, error) {
			return &uentity.User{ID: 42, Username: u.Username}, nil
		},
	}
	uc := New(m, "test-secret", time.Hour)

	token, err := uc.Register(&uentity.User{Username: "alice", Password: "P@ss"})
	if err != nil {
		t.Fatalf("Register returned error: %v", err)
	}
	if token == "" {
		t.Fatalf("expected non-empty token")
	}
}

func TestUseCase_Register_RepoError(t *testing.T) {
	wantErr := errors.New("db down")
	m := &mockRepo{
		RegisterFn: func(u *uentity.User) (*uentity.User, error) {
			return nil, wantErr
		},
	}
	uc := New(m, "test-secret", time.Hour)

	token, err := uc.Register(&uentity.User{Username: "bob", Password: "123"})
	if err == nil {
		t.Fatalf("expected error, got nil (token=%q)", token)
	}
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected repo error %v, got %v", wantErr, err)
	}
}

func TestUseCase_Login_Success(t *testing.T) {
	hashed, _ := hash.HashPassword("correct")
	m := &mockRepo{
		GetUserByUsernameFn: func(username string) (*uentity.User, error) {
			return &uentity.User{ID: 7, Username: "bob", Password: hashed}, nil
		},
	}
	uc := New(m, "test-secret", 2*time.Hour)

	token, err := uc.Login(&uentity.User{Username: "bob", Password: "correct"})
	if err != nil {
		t.Fatalf("Login returned error: %v", err)
	}
	if token == "" {
		t.Fatalf("expected non-empty token")
	}
}

func TestUseCase_Login_UserNotFound(t *testing.T) {
	m := &mockRepo{
		GetUserByUsernameFn: func(username string) (*uentity.User, error) {
			return nil, errors.New("no rows")
		},
	}
	uc := New(m, "test-secret", time.Hour)

	_, err := uc.Login(&uentity.User{Username: "ghost", Password: "x"})
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
	if !errors.Is(err, customError.ErrNotFoundEntity) {
		t.Fatalf("expected ErrNotFoundEntity, got %v", err)
	}
}

func TestUseCase_Login_WrongPassword(t *testing.T) {
	hashed, _ := hash.HashPassword("right-pass")
	m := &mockRepo{
		GetUserByUsernameFn: func(username string) (*uentity.User, error) {
			return &uentity.User{ID: 9, Username: "carol", Password: hashed}, nil
		},
	}
	uc := New(m, "test-secret", time.Hour)

	_, err := uc.Login(&uentity.User{Username: "carol", Password: "WRONG"})
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
	if !errors.Is(err, customError.ErrPasswordNotMatchEntity) {
		t.Fatalf("expected ErrPasswordNotMatchEntity, got %v", err)
	}
}

func TestUseCase_GetUserByUsername_Delegates(t *testing.T) {
	want := &uentity.User{ID: 11, Username: "dave", Password: "hash"}
	m := &mockRepo{
		GetUserByUsernameFn: func(username string) (*uentity.User, error) {
			if username != "dave" {
				t.Fatalf("repo called with %q, want dave", username)
			}
			return want, nil
		},
	}
	uc := New(m, "test-secret", time.Hour)

	got, err := uc.GetUserByUsername("dave")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.ID != want.ID || got.Username != want.Username {
		t.Fatalf("mismatch: got %+v, want %+v", got, want)
	}
}
