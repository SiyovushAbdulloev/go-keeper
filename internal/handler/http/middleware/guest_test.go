package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func setupRouterGuest(next gin.HandlerFunc) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(Guest())
	r.GET("/test", next)
	return r
}

func TestGuest_BlocksWhenAuthorizationPresent(t *testing.T) {
	called := false
	r := setupRouterGuest(func(c *gin.Context) {
		called = true
		c.String(http.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer abc") // непустой -> должно блокировать
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("status: got %d want %d; body=%s", w.Code, http.StatusForbidden, w.Body.String())
	}
	if called {
		t.Fatalf("next handler must NOT be called when Authorization header is present")
	}

	var body map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &body)
	if body["error"] != "already authenticated" {
		t.Fatalf("unexpected error body: %v", body)
	}
}

func TestGuest_AllowsWhenAuthorizationMissing(t *testing.T) {
	called := false
	r := setupRouterGuest(func(c *gin.Context) {
		called = true
		c.String(http.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil) // без заголовка
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status: got %d want %d; body=%s", w.Code, http.StatusOK, w.Body.String())
	}
	if !called {
		t.Fatalf("next handler must be called when Authorization header is missing")
	}
}

func TestGuest_AllowsWhenAuthorizationEmptyValue(t *testing.T) {
	called := false
	r := setupRouterGuest(func(c *gin.Context) {
		called = true
		c.String(http.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "") // пустая строка -> должно пропустить
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status: got %d want %d; body=%s", w.Code, http.StatusOK, w.Body.String())
	}
	if !called {
		t.Fatalf("next handler must be called when Authorization header is empty")
	}
}
