package item

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	ientity "github.com/SiyovushAbdulloev/gopher_keeper/internal/entity/item"
	uentity "github.com/SiyovushAbdulloev/gopher_keeper/internal/entity/user"
	ucase "github.com/SiyovushAbdulloev/gopher_keeper/internal/usecase/item"
	customError "github.com/SiyovushAbdulloev/gopher_keeper/pkg/error"
	"github.com/gin-gonic/gin"
)

// ---------- мок usecase.ItemsUseCase ----------

type mockUC struct {
	CreateFn func(userID int64, in ucase.CreateInput) (int64, error)
	GetFn    func(userID, id int64) (any, error) // возвращаем any, чтобы не тащить конкретику в сигнатуре хелпера
	ListFn   func(userID int64, ty *ientity.ItemType, q string, page, limit int) ([]ientity.Item, error)
	UpdateFn func(userID, id int64, in ucase.UpdateInput) error
	DeleteFn func(userID, id int64) error

	calls struct {
		Create int
		Get    int
		List   int
		Update int
		Delete int
	}
}

func (m *mockUC) Create(userID int64, in ucase.CreateInput) (int64, error) {
	m.calls.Create++
	return m.CreateFn(userID, in)
}
func (m *mockUC) GetByID(userID, id int64) (*ientity.Item, error) {
	m.calls.Get++
	v, err := m.GetFn(userID, id)
	if err != nil {
		return nil, err
	}
	if it, ok := v.(*ientity.Item); ok {
		return it, nil
	}
	return nil, nil
}
func (m *mockUC) List(userID int64, ty *ientity.ItemType, q string, page, limit int) ([]ientity.Item, error) {
	m.calls.List++
	return m.ListFn(userID, ty, q, page, limit)
}
func (m *mockUC) Update(userID, id int64, in ucase.UpdateInput) error {
	m.calls.Update++
	return m.UpdateFn(userID, id, in)
}
func (m *mockUC) Delete(userID, id int64) error {
	m.calls.Delete++
	return m.DeleteFn(userID, id)
}

// ---------- helpers ----------

func routerWithAuth(h *Handler, userID int) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	// имитируем Authenticate: кладём user в контекст
	r.Use(func(c *gin.Context) {
		c.Set("user", &uentity.User{ID: userID, Username: "test"})
		c.Next()
	})
	defineRoutes(r, h)
	return r
}

func routerNoAuth(h *Handler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	defineRoutes(r, h)
	return r
}

func defineRoutes(r *gin.Engine, h *Handler) {
	r.POST("/api/items", h.Create)
	r.GET("/api/items", h.List)
	r.GET("/api/items/:id", h.Get)
	r.PUT("/api/items/:id", h.Update)
	r.DELETE("/api/items/:id", h.Delete)
}

func asJSON(t *testing.T, v any) *bytes.Buffer {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return bytes.NewBuffer(b)
}

func parseJSON(t *testing.T, w *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var m map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &m)
	return m
}

// -------------- TESTS: Create --------------

func TestCreate_Success(t *testing.T) {
	uc := &mockUC{
		CreateFn: func(userID int64, in ucase.CreateInput) (int64, error) {
			if userID != 7 || in.Title != "GitHub" || in.Type != ientity.ItemLogin {
				t.Fatalf("bad Create args: userID=%d in=%+v", userID, in)
			}
			return 123, nil
		},
	}
	h := New(uc)
	r := routerWithAuth(h, 7)

	body := map[string]any{
		"type":  "login",
		"title": "GitHub",
		"meta":  map[string]any{"site": "github.com"},
		"data":  map[string]any{"login": "me", "password": "x"},
	}
	req := httptest.NewRequest(http.MethodPost, "/api/items", asJSON(t, body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status got %d want %d; body=%s", w.Code, http.StatusOK, w.Body.String())
	}
	j := parseJSON(t, w)
	if j["id"] != float64(123) { // json.Unmarshal числа -> float64
		t.Fatalf("id mismatch: %v", j)
	}
	if uc.calls.Create != 1 {
		t.Fatalf("usecase.Create calls=%d", uc.calls.Create)
	}
}

func TestCreate_BadJSON(t *testing.T) {
	uc := &mockUC{
		CreateFn: func(int64, ucase.CreateInput) (int64, error) { return 0, nil },
	}
	h := New(uc)
	r := routerWithAuth(h, 1)

	req := httptest.NewRequest(http.MethodPost, "/api/items", bytes.NewBufferString("{"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status got %d want %d", w.Code, http.StatusBadRequest)
	}
	if uc.calls.Create != 0 {
		t.Fatalf("usecase.Create must not be called")
	}
}

func TestCreate_InvalidValueFromUC(t *testing.T) {
	uc := &mockUC{
		CreateFn: func(int64, ucase.CreateInput) (int64, error) { return 0, customError.ErrInvalidValue },
	}
	h := New(uc)
	r := routerWithAuth(h, 1)

	body := map[string]any{"type": "login", "title": "", "meta": map[string]any{}}
	req := httptest.NewRequest(http.MethodPost, "/api/items", asJSON(t, body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status got %d want %d", w.Code, http.StatusBadRequest)
	}
}

func TestCreate_InternalErrorFromUC(t *testing.T) {
	uc := &mockUC{
		CreateFn: func(int64, ucase.CreateInput) (int64, error) { return 0, errors.New("db down") },
	}
	h := New(uc)
	r := routerWithAuth(h, 1)

	req := httptest.NewRequest(http.MethodPost, "/api/items", asJSON(t, map[string]any{
		"type": "text", "title": "t", "meta": map[string]any{},
	}))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status got %d want %d", w.Code, http.StatusInternalServerError)
	}
}

func TestCreate_Unauthorized(t *testing.T) {
	uc := &mockUC{
		CreateFn: func(int64, ucase.CreateInput) (int64, error) { return 0, nil },
	}
	h := New(uc)
	r := routerNoAuth(h)

	req := httptest.NewRequest(http.MethodPost, "/api/items", asJSON(t, map[string]any{
		"type": "text", "title": "t", "meta": map[string]any{},
	}))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status got %d want %d", w.Code, http.StatusUnauthorized)
	}
}

// -------------- TESTS: Get --------------

func TestGet_Success(t *testing.T) {
	item := &ientity.Item{ID: 42, UserID: 7, Type: ientity.ItemText, Title: "note", Meta: map[string]any{"k": "v"}}
	uc := &mockUC{
		GetFn: func(userID, id int64) (any, error) {
			if userID != 7 || id != 42 {
				t.Fatalf("bad GetByID args: userID=%d id=%d", userID, id)
			}
			return item, nil
		},
	}
	h := New(uc)
	r := routerWithAuth(h, 7)

	req := httptest.NewRequest(http.MethodGet, "/api/items/42", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status got %d want %d; body=%s", w.Code, http.StatusOK, w.Body.String())
	}
	var got ientity.Item
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got.ID != 42 || got.Title != "note" {
		t.Fatalf("item mismatch: %+v", got)
	}
}

func TestGet_NotFound(t *testing.T) {
	uc := &mockUC{
		GetFn: func(int64, int64) (any, error) { return nil, customError.ErrNotFoundEntity },
	}
	h := New(uc)
	r := routerWithAuth(h, 1)

	req := httptest.NewRequest(http.MethodGet, "/api/items/99", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("status got %d want %d", w.Code, http.StatusNotFound)
	}
}

func TestGet_BadID(t *testing.T) {
	uc := &mockUC{}
	h := New(uc)
	r := routerWithAuth(h, 1)

	req := httptest.NewRequest(http.MethodGet, "/api/items/abc", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status got %d want %d", w.Code, http.StatusBadRequest)
	}
}

// -------------- TESTS: List --------------

func TestList_Success(t *testing.T) {
	uc := &mockUC{
		ListFn: func(userID int64, ty *ientity.ItemType, q string, page, limit int) ([]ientity.Item, error) {
			if userID != 5 || q != "git" || page != 2 || limit != 10 {
				t.Fatalf("bad List args: uid=%d q=%q p=%d l=%d", userID, q, page, limit)
			}
			if ty == nil || *ty != ientity.ItemLogin {
				t.Fatalf("type mismatch: %v", ty)
			}
			return []ientity.Item{{ID: 1, UserID: 5, Type: ientity.ItemLogin, Title: "acc"}}, nil
		},
	}
	h := New(uc)
	r := routerWithAuth(h, 5)

	req := httptest.NewRequest(http.MethodGet, "/api/items?type=login&q=git&page=2&limit=10", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status got %d want %d; body=%s", w.Code, http.StatusOK, w.Body.String())
	}
	var list []ientity.Item
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(list) != 1 || list[0].Type != ientity.ItemLogin {
		t.Fatalf("unexpected list: %+v", list)
	}
}

func TestList_Error(t *testing.T) {
	uc := &mockUC{
		ListFn: func(int64, *ientity.ItemType, string, int, int) ([]ientity.Item, error) {
			return nil, errors.New("db")
		},
	}
	h := New(uc)
	r := routerWithAuth(h, 1)

	req := httptest.NewRequest(http.MethodGet, "/api/items", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status got %d want %d", w.Code, http.StatusInternalServerError)
	}
}

func TestList_Unauthorized(t *testing.T) {
	uc := &mockUC{}
	h := New(uc)
	r := routerNoAuth(h)

	req := httptest.NewRequest(http.MethodGet, "/api/items", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status got %d want %d", w.Code, http.StatusUnauthorized)
	}
}

// -------------- TESTS: Update --------------

func TestUpdate_Success(t *testing.T) {
	uc := &mockUC{
		UpdateFn: func(userID, id int64, in ucase.UpdateInput) error {
			if userID != 7 || id != 10 || in.Title != "New" || in.Meta["m"] != "v" {
				return errors.New("bad args")
			}
			return nil
		},
	}
	h := New(uc)
	r := routerWithAuth(h, 7)

	body := map[string]any{"title": "New", "meta": map[string]any{"m": "v"}, "data": map[string]any{"content": "txt"}}
	req := httptest.NewRequest(http.MethodPut, "/api/items/10", asJSON(t, body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status got %d want %d; body=%s", w.Code, http.StatusOK, w.Body.String())
	}
	j := parseJSON(t, w)
	if j["status"] != "ok" {
		t.Fatalf("status body mismatch: %v", j)
	}
}

func TestUpdate_BadJSON(t *testing.T) {
	uc := &mockUC{}
	h := New(uc)
	r := routerWithAuth(h, 1)

	req := httptest.NewRequest(http.MethodPut, "/api/items/1", bytes.NewBufferString("{"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status got %d want %d", w.Code, http.StatusBadRequest)
	}
}

func TestUpdate_BadID(t *testing.T) {
	uc := &mockUC{}
	h := New(uc)
	r := routerWithAuth(h, 1)

	req := httptest.NewRequest(http.MethodPut, "/api/items/abc", asJSON(t, map[string]any{"title": "t", "meta": map[string]any{}}))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status got %d want %d", w.Code, http.StatusBadRequest)
	}
}

func TestUpdate_InvalidValueFromUC(t *testing.T) {
	uc := &mockUC{
		UpdateFn: func(int64, int64, ucase.UpdateInput) error { return customError.ErrInvalidValue },
	}
	h := New(uc)
	r := routerWithAuth(h, 1)

	req := httptest.NewRequest(http.MethodPut, "/api/items/1", asJSON(t, map[string]any{"title": "", "meta": map[string]any{}}))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status got %d want %d", w.Code, http.StatusBadRequest)
	}
}

func TestUpdate_NotFound(t *testing.T) {
	uc := &mockUC{
		UpdateFn: func(int64, int64, ucase.UpdateInput) error { return customError.ErrNotFoundEntity },
	}
	h := New(uc)
	r := routerWithAuth(h, 1)

	req := httptest.NewRequest(http.MethodPut, "/api/items/9", asJSON(t, map[string]any{"title": "t", "meta": map[string]any{}}))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("status got %d want %d", w.Code, http.StatusNotFound)
	}
}

// -------------- TESTS: Delete --------------

func TestDelete_Success(t *testing.T) {
	uc := &mockUC{
		DeleteFn: func(userID, id int64) error {
			if userID != 3 || id != 11 {
				return errors.New("bad ids")
			}
			return nil
		},
	}
	h := New(uc)
	r := routerWithAuth(h, 3)

	req := httptest.NewRequest(http.MethodDelete, "/api/items/11", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("status got %d want %d; body=%s", w.Code, http.StatusNoContent, w.Body.String())
	}
}

func TestDelete_NotFound(t *testing.T) {
	uc := &mockUC{
		DeleteFn: func(int64, int64) error { return customError.ErrNotFoundEntity },
	}
	h := New(uc)
	r := routerWithAuth(h, 1)

	req := httptest.NewRequest(http.MethodDelete, "/api/items/77", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("status got %d want %d", w.Code, http.StatusNotFound)
	}
}

func TestDelete_BadID(t *testing.T) {
	uc := &mockUC{}
	h := New(uc)
	r := routerWithAuth(h, 1)

	req := httptest.NewRequest(http.MethodDelete, "/api/items/NaN", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status got %d want %d", w.Code, http.StatusBadRequest)
	}
}

func TestDelete_Unauthorized(t *testing.T) {
	uc := &mockUC{}
	h := New(uc)
	r := routerNoAuth(h)

	req := httptest.NewRequest(http.MethodDelete, "/api/items/1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status got %d want %d", w.Code, http.StatusUnauthorized)
	}
}
