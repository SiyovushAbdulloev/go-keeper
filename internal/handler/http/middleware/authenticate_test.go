package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	uentity "github.com/SiyovushAbdulloev/gopher_keeper/internal/entity/user"
	"github.com/SiyovushAbdulloev/gopher_keeper/internal/repository"
	jwtutil "github.com/SiyovushAbdulloev/gopher_keeper/pkg/utils/jwt"
	"github.com/gin-gonic/gin"
)

// --- мок репозитория, реализующий repository.AuthRepository ---

type mockRepo struct {
	GetUserByIDFn       func(int) (*uentity.User, error)
	RegisterFn          func(*uentity.User) (*uentity.User, error)
	GetUserByUsernameFn func(string) (*uentity.User, error)

	calls struct {
		GetUserByID int
	}
}

var _ repository.AuthRepository = (*mockRepo)(nil)

func (m *mockRepo) GetUserByID(id int) (*uentity.User, error) {
	m.calls.GetUserByID++
	return m.GetUserByIDFn(id)
}
func (m *mockRepo) Register(u *uentity.User) (*uentity.User, error) {
	if m.RegisterFn != nil {
		return m.RegisterFn(u)
	}
	return nil, nil
}
func (m *mockRepo) GetUserByUsername(username string) (*uentity.User, error) {
	if m.GetUserByUsernameFn != nil {
		return m.GetUserByUsernameFn(username)
	}
	return nil, nil
}

// --- helpers ---

func setupRouter(secret string, repo repository.AuthRepository, next gin.HandlerFunc) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/protected", Authenticate(secret, repo), next)
	return r
}

func parseJSONBody(t *testing.T, w *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var m map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &m)
	return m
}

// -------------------- TESTS --------------------

func TestAuthenticate_NoCookie(t *testing.T) {
	nextCalled := false
	repo := &mockRepo{
		GetUserByIDFn: func(int) (*uentity.User, error) { t.Fatalf("repo should not be called"); return nil, nil },
	}
	r := setupRouter("secret", repo, func(c *gin.Context) {
		nextCalled = true
		c.String(http.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil) // без cookie
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status: got %d want %d, body=%s", w.Code, http.StatusUnauthorized, w.Body.String())
	}
	if nextCalled {
		t.Fatalf("next handler must NOT be called")
	}
	j := parseJSONBody(t, w)
	if j["error"] != "not authenticated" {
		t.Fatalf("unexpected error: %v", j)
	}
	if repo.calls.GetUserByID != 0 {
		t.Fatalf("GetUserByID should not be called")
	}
}

func TestAuthenticate_WrongSecret_InvalidToken(t *testing.T) {
	// подпишем токен одним секретом, проверим другим
	token, _ := jwtutil.JWTString(10, "secret-A", time.Hour)

	nextCalled := false
	repo := &mockRepo{
		GetUserByIDFn: func(int) (*uentity.User, error) { t.Fatalf("repo should not be called"); return nil, nil },
	}
	r := setupRouter("secret-B", repo, func(c *gin.Context) {
		nextCalled = true
		c.String(http.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.AddCookie(&http.Cookie{Name: "Authorization", Value: token, Path: "/"})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status: got %d want %d, body=%s", w.Code, http.StatusUnauthorized, w.Body.String())
	}
	if nextCalled {
		t.Fatalf("next handler must NOT be called")
	}
	j := parseJSONBody(t, w)
	if j["error"] != "wrong jwt token" {
		t.Fatalf("unexpected error: %v", j)
	}
	if repo.calls.GetUserByID != 0 {
		t.Fatalf("GetUserByID should not be called")
	}
}

func TestAuthenticate_UserNotFound(t *testing.T) {
	secret := "s3cr3t"
	token, _ := jwtutil.JWTString(777, secret, time.Hour)

	nextCalled := false
	repo := &mockRepo{
		GetUserByIDFn: func(id int) (*uentity.User, error) {
			if id != 777 {
				t.Fatalf("expected id 777, got %d", id)
			}
			return nil, assertErr("not found") // вернём ошибку
		},
	}
	r := setupRouter(secret, repo, func(c *gin.Context) {
		nextCalled = true
		c.String(http.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.AddCookie(&http.Cookie{Name: "Authorization", Value: token, Path: "/"})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status: got %d want %d, body=%s", w.Code, http.StatusUnauthorized, w.Body.String())
	}
	if nextCalled {
		t.Fatalf("next handler must NOT be called")
	}
	j := parseJSONBody(t, w)
	if j["error"] != "user not found" {
		t.Fatalf("unexpected error: %v", j)
	}
	if repo.calls.GetUserByID != 1 {
		t.Fatalf("GetUserByID should be called once, got %d", repo.calls.GetUserByID)
	}
}

func TestAuthenticate_Success_WithBareToken(t *testing.T) {
	secret := "key"
	uid := 42
	token, _ := jwtutil.JWTString(uid, secret, time.Hour)

	nextCalled := false
	var captured any
	repo := &mockRepo{
		GetUserByIDFn: func(id int) (*uentity.User, error) {
			if id != uid {
				t.Fatalf("expected id %d, got %d", uid, id)
			}
			return &uentity.User{ID: uid, Username: "alice"}, nil
		},
	}
	r := setupRouter(secret, repo, func(c *gin.Context) {
		nextCalled = true
		if v, ok := c.Get("user"); ok {
			captured = v
		}
		c.String(http.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.AddCookie(&http.Cookie{Name: "Authorization", Value: token, Path: "/"})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status: got %d want %d, body=%s", w.Code, http.StatusOK, w.Body.String())
	}
	if !nextCalled {
		t.Fatalf("next handler must be called")
	}
	user, ok := captured.(*uentity.User)
	if !ok || user == nil || user.ID != uid || user.Username != "alice" {
		t.Fatalf("context user not set correctly: %#v", captured)
	}
	if repo.calls.GetUserByID != 1 {
		t.Fatalf("GetUserByID should be called once, got %d", repo.calls.GetUserByID)
	}
}

func TestAuthenticate_Success_WithBearerPrefixInCookie(t *testing.T) {
	secret := "key2"
	uid := 99
	rawToken, _ := jwtutil.JWTString(uid, secret, time.Hour)
	token := "Bearer " + rawToken // middleware должен обрезать префикс

	nextCalled := false
	repo := &mockRepo{
		GetUserByIDFn: func(id int) (*uentity.User, error) {
			if id != uid {
				t.Fatalf("expected id %d, got %d", uid, id)
			}
			return &uentity.User{ID: uid, Username: "bob"}, nil
		},
	}
	r := setupRouter(secret, repo, func(c *gin.Context) {
		nextCalled = true
		c.String(http.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.AddCookie(&http.Cookie{Name: "Authorization", Value: token, Path: "/"})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status: got %d want %d, body=%s", w.Code, http.StatusOK, w.Body.String())
	}
	if !nextCalled {
		t.Fatalf("next handler must be called")
	}
	if repo.calls.GetUserByID != 1 {
		t.Fatalf("GetUserByID should be called once, got %d", repo.calls.GetUserByID)
	}
}

// небольшой помощник для возврата ошибки без привязки к типу
type assertErr string

func (e assertErr) Error() string { return string(e) }
