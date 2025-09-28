package hash

import (
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestHashPassword_AndCheck_Success(t *testing.T) {
	const pwd = "P@ssw0rd!"
	hashed, err := HashPassword(pwd)
	if err != nil {
		t.Fatalf("HashPassword error: %v", err)
	}
	if hashed == "" {
		t.Fatalf("expected non-empty hash")
	}
	if hashed == pwd {
		t.Fatalf("hash must not equal plaintext")
	}
	if !CheckPassword(pwd, hashed) {
		t.Fatalf("CheckPassword should return true for correct password")
	}
	// Проверим cost
	cost, err := bcrypt.Cost([]byte(hashed))
	if err != nil {
		t.Fatalf("bcrypt.Cost error: %v", err)
	}
	if cost != bcrypt.DefaultCost {
		t.Fatalf("unexpected cost: got %d want %d", cost, bcrypt.DefaultCost)
	}
}

func TestHashPassword_ProducesDifferentHashEachTime(t *testing.T) {
	const pwd = "same-password"
	h1, err := HashPassword(pwd)
	if err != nil {
		t.Fatalf("HashPassword #1 error: %v", err)
	}
	h2, err := HashPassword(pwd)
	if err != nil {
		t.Fatalf("HashPassword #2 error: %v", err)
	}
	if h1 == h2 {
		t.Fatalf("hashes for the same password should differ (salted bcrypt)")
	}
}

func TestCheckPassword_WrongPassword(t *testing.T) {
	h, err := HashPassword("secret")
	if err != nil {
		t.Fatalf("HashPassword error: %v", err)
	}
	if CheckPassword("wrong", h) {
		t.Fatalf("CheckPassword must return false for wrong password")
	}
}

func TestHashPassword_EmptyPassword(t *testing.T) {
	h, err := HashPassword("")
	if err != nil {
		t.Fatalf("HashPassword(\"\") error: %v", err)
	}
	if !CheckPassword("", h) {
		t.Fatalf("CheckPassword should return true for empty password hash")
	}
}
