package jwt

import (
	"crypto/rand"
	"crypto/rsa"
	"testing"
	"time"

	jwtlib "github.com/golang-jwt/jwt"
)

func TestJWTString_And_Check_Success(t *testing.T) {
	secret := "s3cr3t!"
	id := 123
	token, err := JWTString(id, secret, time.Hour)
	if err != nil {
		t.Fatalf("JWTString error: %v", err)
	}
	if token == "" {
		t.Fatalf("expected non-empty token")
	}
	got := CheckJWT(token, secret)
	if got != id {
		t.Fatalf("CheckJWT: got %d, want %d", got, id)
	}
}

func TestCheckJWT_WrongSecret(t *testing.T) {
	token, err := JWTString(7, "secret-A", time.Hour)
	if err != nil {
		t.Fatalf("JWTString error: %v", err)
	}
	if got := CheckJWT(token, "secret-B"); got != -1 {
		t.Fatalf("expected -1 for wrong secret, got %d", got)
	}
}

func TestCheckJWT_Expired(t *testing.T) {
	// Выпускаем токен уже просроченным (expiry < 0), без sleep и гонок по времени.
	token, err := JWTString(42, "k", -1*time.Second)
	if err != nil {
		t.Fatalf("JWTString error: %v", err)
	}
	if got := CheckJWT(token, "k"); got != -1 {
		t.Fatalf("expected -1 for expired token, got %d", got)
	}
}

func TestCheckJWT_InvalidString(t *testing.T) {
	if got := CheckJWT("not.a.jwt", "whatever"); got != -1 {
		t.Fatalf("expected -1 for invalid token string, got %d", got)
	}
}

func TestCheckJWT_WrongAlg_RS256(t *testing.T) {
	// Подписываем RS256, а CheckJWT принимает только HMAC-алгоритмы.
	priv, err := rsa.GenerateKey(rand.Reader, 1024) // для теста достаточно
	if err != nil {
		t.Fatalf("rsa.GenerateKey: %v", err)
	}
	claims := Claims{
		StandardClaims: jwtlib.StandardClaims{
			ExpiresAt: time.Now().Add(time.Hour).Unix(),
		},
		UserID: 99,
	}
	rsTok := jwtlib.NewWithClaims(jwtlib.SigningMethodRS256, claims)
	rsStr, err := rsTok.SignedString(priv)
	if err != nil {
		t.Fatalf("sign RS256: %v", err)
	}
	if got := CheckJWT(rsStr, "any"); got != -1 {
		t.Fatalf("expected -1 for non-HMAC algorithm, got %d", got)
	}
}
