package auth

import (
	"bytes"
	"encoding/json"
	uentity "github.com/SiyovushAbdulloev/gopher_keeper/internal/entity/user"
	"github.com/SiyovushAbdulloev/gopher_keeper/internal/usecase"
	customError "github.com/SiyovushAbdulloev/gopher_keeper/pkg/error"
	"github.com/gin-gonic/gin"
	"net/http"
	"net/http/httptest"
	"testing"
)

type mockUC struct {
	RegisterFn          func(*uentity.User) (string, error)
	LoginFn             func(*uentity.User) (string, error)
	GetUserByUsernameFn func(string) (*uentity.User, error)
}

var _ usecase.AuthUseCase = (*mockUC)(nil)

func (m *mockUC) Register(u *uentity.User) (string, error) {
	return m.RegisterFn(u)
}
func (m *mockUC) Login(u *uentity.User) (string, error) {
	return m.LoginFn(u)
}
func (m *mockUC) GetUserByUsername(username string) (*uentity.User, error) {
	return m.GetUserByUsernameFn(username)
}

// ---- helper ----

func setupRouter(h *Handler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	// без middleware, чтобы не мешал тестам
	r.POST("/api/register", h.Register)
	r.POST("/api/login", h.Login)
	return r
}

func getJSON(resp *httptest.ResponseRecorder) map[string]any {
	var m map[string]any
	_ = json.Unmarshal(resp.Body.Bytes(), &m)
	return m
}

// -------------------- TESTS --------------------

func TestRegister_NewUser_Success(t *testing.T) {
	token := "tok_new_user"
	uc := &mockUC{
		// пользователя нет
		GetUserByUsernameFn: func(username string) (*uentity.User, error) { return nil, customError.ErrNotFoundEntity },
		// регистрация успешна
		RegisterFn: func(u *uentity.User) (string, error) { return token, nil },
		LoginFn:    func(u *uentity.User) (string, error) { return "", nil }, // не должен вызываться
	}
	h := New(uc)
	r := setupRouter(h)

	body := `{"username":"alice","password":"P@ss"}`
	req := httptest.NewRequest(http.MethodPost, "/api/register", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status: got %d want %d, body=%s", w.Code, http.StatusOK, w.Body.String())
	}
	j := getJSON(w)
	if j["token"] != token {
		t.Fatalf("token mismatch: got %v want %v", j["token"], token)
	}
	// проверим cookie Authorization
	resp := w.Result()
	found := false
	for _, c := range resp.Cookies() {
		if c.Name == "Authorization" && c.Value == token && c.Path == "/" && c.MaxAge == 3600 {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("Authorization cookie not set or invalid")
	}
}

func TestRegister_ExistingUser_LoginFlow_Success(t *testing.T) {
	token := "tok_login_flow"
	uc := &mockUC{
		// пользователь существует -> хендлер должен вызвать Login
		GetUserByUsernameFn: func(username string) (*uentity.User, error) {
			return &uentity.User{ID: 1, Username: username}, nil
		},
		LoginFn:    func(u *uentity.User) (string, error) { return token, nil },
		RegisterFn: func(u *uentity.User) (string, error) { t.Fatalf("Register must not be called"); return "", nil },
	}
	h := New(uc)
	r := setupRouter(h)

	body := `{"username":"bob","password":"correct"}`
	req := httptest.NewRequest(http.MethodPost, "/api/register", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status: got %d want %d, body=%s", w.Code, http.StatusOK, w.Body.String())
	}
	j := getJSON(w)
	if j["token"] != token {
		t.Fatalf("token mismatch: got %v want %v", j["token"], token)
	}
}

func TestRegister_ExistingUser_WrongPassword(t *testing.T) {
	uc := &mockUC{
		GetUserByUsernameFn: func(username string) (*uentity.User, error) {
			return &uentity.User{ID: 1, Username: username}, nil
		},
		LoginFn:    func(u *uentity.User) (string, error) { return "", customError.ErrPasswordNotMatchEntity },
		RegisterFn: func(u *uentity.User) (string, error) { t.Fatalf("Register must not be called"); return "", nil },
	}
	h := New(uc)
	r := setupRouter(h)

	body := `{"username":"bob","password":"wrong"}`
	req := httptest.NewRequest(http.MethodPost, "/api/register", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status: got %d want %d, body=%s", w.Code, http.StatusUnauthorized, w.Body.String())
	}
	j := getJSON(w)
	if _, ok := j["error"]; !ok {
		t.Fatalf("expected error message in body")
	}
}

func TestRegister_BadJSON(t *testing.T) {
	uc := &mockUC{
		GetUserByUsernameFn: func(username string) (*uentity.User, error) { return nil, customError.ErrNotFoundEntity },
		RegisterFn:          func(u *uentity.User) (string, error) { return "tok", nil },
		LoginFn:             func(u *uentity.User) (string, error) { return "tok", nil },
	}
	h := New(uc)
	r := setupRouter(h)

	req := httptest.NewRequest(http.MethodPost, "/api/register", bytes.NewBufferString(`{`)) // сломанный JSON
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status: got %d want %d, body=%s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}

func TestLogin_Success(t *testing.T) {
	token := "tok_login_ok"
	uc := &mockUC{
		LoginFn:             func(u *uentity.User) (string, error) { return token, nil },
		GetUserByUsernameFn: func(username string) (*uentity.User, error) { return nil, nil },
		RegisterFn:          func(u *uentity.User) (string, error) { return "", nil },
	}
	h := New(uc)
	r := setupRouter(h)

	body := `{"username":"carol","password":"correct"}`
	req := httptest.NewRequest(http.MethodPost, "/api/login", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status: got %d want %d, body=%s", w.Code, http.StatusOK, w.Body.String())
	}
	j := getJSON(w)
	if j["token"] != token {
		t.Fatalf("token mismatch: got %v want %v", j["token"], token)
	}
	// cookie должен быть установлен
	resp := w.Result()
	ok := false
	for _, c := range resp.Cookies() {
		if c.Name == "Authorization" && c.Value == token && c.MaxAge == 3600 && c.Path == "/" {
			ok = true
			break
		}
	}
	if !ok {
		t.Fatalf("Authorization cookie not set or invalid")
	}
}

func TestLogin_Unauthorized(t *testing.T) {
	uc := &mockUC{
		LoginFn:             func(u *uentity.User) (string, error) { return "", customError.ErrPasswordNotMatchEntity },
		GetUserByUsernameFn: func(username string) (*uentity.User, error) { return nil, nil },
		RegisterFn:          func(u *uentity.User) (string, error) { return "", nil },
	}
	h := New(uc)
	r := setupRouter(h)

	body := `{"username":"carol","password":"wrong"}`
	req := httptest.NewRequest(http.MethodPost, "/api/login", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status: got %d want %d, body=%s", w.Code, http.StatusUnauthorized, w.Body.String())
	}
	j := getJSON(w)
	if _, ok := j["error"]; !ok {
		t.Fatalf("expected error message in body")
	}
}

func TestLogin_BadJSON(t *testing.T) {
	uc := &mockUC{
		LoginFn:             func(u *uentity.User) (string, error) { return "tok", nil },
		GetUserByUsernameFn: func(username string) (*uentity.User, error) { return nil, nil },
		RegisterFn:          func(u *uentity.User) (string, error) { return "", nil },
	}
	h := New(uc)
	r := setupRouter(h)

	req := httptest.NewRequest(http.MethodPost, "/api/login", bytes.NewBufferString(`{`)) // сломанный JSON
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status: got %d want %d, body=%s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}
