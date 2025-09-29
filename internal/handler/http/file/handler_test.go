package file

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	fentity "github.com/SiyovushAbdulloev/gopher_keeper/internal/entity/file"
	uentity "github.com/SiyovushAbdulloev/gopher_keeper/internal/entity/user"
	ucase "github.com/SiyovushAbdulloev/gopher_keeper/internal/usecase/file"
	customError "github.com/SiyovushAbdulloev/gopher_keeper/pkg/error"
	"github.com/gin-gonic/gin"
)

// ---- mock FilesUseCase ----

type mockUC struct {
	CreateFn func(userID int64, name string, content []byte) (struct {
		ID     int64
		Name   string
		Size   int64
		SHA256 []byte
	}, error)
	GetFn    func(userID, id int64) (*fentity.File, error)
	DeleteFn func(userID, id int64) error

	calls struct{ Create, Get, Delete int }
}

func (m *mockUC) Create(userID int64, name string, content []byte) (ucase.CreateOutput, error) {
	m.calls.Create++
	if m.CreateFn == nil {
		return ucase.CreateOutput{}, nil
	}
	out, err := m.CreateFn(userID, name, content)
	return ucase.CreateOutput{ID: out.ID, Name: out.Name, Size: out.Size, SHA256: out.SHA256}, err
}

func (m *mockUC) Get(userID, id int64) (*fentity.File, error) {
	m.calls.Get++
	return m.GetFn(userID, id)
}

func (m *mockUC) Delete(userID, id int64) error {
	m.calls.Delete++
	return m.DeleteFn(userID, id)
}

// ---- helpers ----

func routerWithUser(h *Handler, userID int) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	// имитируем Authenticate: кладём user в контекст
	r.Use(func(c *gin.Context) {
		c.Set("user", &uentity.User{ID: userID, Username: "tester"})
		c.Next()
	})
	r.POST("/api/files", h.Upload)
	r.GET("/api/files/:id", h.Download)
	r.DELETE("/api/files/:id", h.Delete)
	return r
}

func routerNoUser(h *Handler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/api/files", h.Upload)
	r.GET("/api/files/:id", h.Download)
	r.DELETE("/api/files/:id", h.Delete)
	return r
}

func multipartBody(t *testing.T, fieldName, filename string, content []byte, extra map[string]string) (*bytes.Buffer, string) {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fw, err := w.CreateFormFile(fieldName, filename)
	if err != nil {
		t.Fatalf("CreateFormFile: %v", err)
	}
	if _, err := fw.Write(content); err != nil {
		t.Fatalf("write file: %v", err)
	}
	for k, v := range extra {
		_ = w.WriteField(k, v)
	}
	_ = w.Close()
	return &buf, w.FormDataContentType()
}

func parseJSON(t *testing.T, w *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var m map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &m)
	return m
}

// ---- TESTS: Upload ----

func TestUpload_Success(t *testing.T) {
	uc := &mockUC{
		CreateFn: func(userID int64, name string, content []byte) (struct {
			ID     int64
			Name   string
			Size   int64
			SHA256 []byte
		}, error) {
			if userID != 7 || name != "hello.txt" || string(content) != "hello" {
				t.Fatalf("bad Create args: uid=%d name=%q content=%q", userID, name, string(content))
			}
			return struct {
				ID     int64
				Name   string
				Size   int64
				SHA256 []byte
			}{ID: 123, Name: name, Size: 5}, nil
		},
	}
	h := New(uc)
	r := routerWithUser(h, 7)

	body, ctype := multipartBody(t, "file", "hello.txt", []byte("hello"), nil)
	req := httptest.NewRequest(http.MethodPost, "/api/files", body)
	req.Header.Set("Content-Type", ctype)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status %d, body=%s", w.Code, w.Body.String())
	}
	m := parseJSON(t, w)
	if m["file_id"] != float64(123) || m["name"] != "hello.txt" || m["size"] != float64(5) {
		t.Fatalf("resp mismatch: %v", m)
	}
	if uc.calls.Create != 1 {
		t.Fatalf("usecase.Create calls=%d", uc.calls.Create)
	}
}

func TestUpload_MissingFile_BadRequest(t *testing.T) {
	uc := &mockUC{}
	h := New(uc)
	r := routerWithUser(h, 1)

	// multipart без поля "file"
	var buf bytes.Buffer
	wr := multipart.NewWriter(&buf)
	_ = wr.WriteField("name", "x.txt")
	_ = wr.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/files", &buf)
	req.Header.Set("Content-Type", wr.FormDataContentType())
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	if resp.Code != http.StatusBadRequest {
		t.Fatalf("status got %d want %d", resp.Code, http.StatusBadRequest)
	}
	if uc.calls.Create != 0 {
		t.Fatalf("usecase.Create must not be called")
	}
}

func TestUpload_Unauthorized(t *testing.T) {
	uc := &mockUC{}
	h := New(uc)
	r := routerNoUser(h)

	body, ctype := multipartBody(t, "file", "a.txt", []byte("a"), nil)
	req := httptest.NewRequest(http.MethodPost, "/api/files", body)
	req.Header.Set("Content-Type", ctype)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status got %d want %d", w.Code, http.StatusUnauthorized)
	}
}

func TestUpload_InvalidFromUC_400(t *testing.T) {
	uc := &mockUC{
		CreateFn: func(int64, string, []byte) (struct {
			ID     int64
			Name   string
			Size   int64
			SHA256 []byte
		}, error) {
			return struct {
				ID     int64
				Name   string
				Size   int64
				SHA256 []byte
			}{}, customError.ErrInvalidValue
		},
	}
	h := New(uc)
	r := routerWithUser(h, 1)

	body, ctype := multipartBody(t, "file", "a.txt", []byte("a"), nil)
	req := httptest.NewRequest(http.MethodPost, "/api/files", body)
	req.Header.Set("Content-Type", ctype)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status got %d want %d", w.Code, http.StatusBadRequest)
	}
}

func TestUpload_InternalError_500(t *testing.T) {
	uc := &mockUC{
		CreateFn: func(int64, string, []byte) (struct {
			ID     int64
			Name   string
			Size   int64
			SHA256 []byte
		}, error) {
			return struct {
				ID     int64
				Name   string
				Size   int64
				SHA256 []byte
			}{}, io.ErrUnexpectedEOF
		},
	}
	h := New(uc)
	r := routerWithUser(h, 1)

	body, ctype := multipartBody(t, "file", "a.txt", []byte("a"), nil)
	req := httptest.NewRequest(http.MethodPost, "/api/files", body)
	req.Header.Set("Content-Type", ctype)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status got %d want %d", w.Code, http.StatusInternalServerError)
	}
}

// ---- TESTS: Download ----

func TestDownload_Success(t *testing.T) {
	content := []byte("DATA")
	uc := &mockUC{
		GetFn: func(userID, id int64) (*fentity.File, error) {
			if userID != 3 || id != 99 {
				t.Fatalf("bad Get args: uid=%d id=%d", userID, id)
			}
			return &fentity.File{
				ID:      99,
				UserID:  3,
				Name:    "file.bin",
				Size:    int64(len(content)),
				Content: content,
			}, nil
		},
	}
	h := New(uc)
	r := routerWithUser(h, 3)

	req := httptest.NewRequest(http.MethodGet, "/api/files/99", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status got %d want %d; body=%s", w.Code, http.StatusOK, w.Body.String())
	}
	if !bytes.Equal(w.Body.Bytes(), content) {
		t.Fatalf("content mismatch: %q", string(w.Body.Bytes()))
	}
	disp := w.Header().Get("Content-Disposition")
	if !strings.Contains(disp, `filename="file.bin"`) {
		t.Fatalf("missing/invalid Content-Disposition: %q", disp)
	}
	if uc.calls.Get != 1 {
		t.Fatalf("usecase.Get calls=%d", uc.calls.Get)
	}
}

func TestDownload_NotFound(t *testing.T) {
	uc := &mockUC{GetFn: func(int64, int64) (*fentity.File, error) { return nil, customError.ErrNotFoundEntity }}
	h := New(uc)
	r := routerWithUser(h, 1)

	req := httptest.NewRequest(http.MethodGet, "/api/files/1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("status got %d want %d", w.Code, http.StatusNotFound)
	}
}

func TestDownload_BadID(t *testing.T) {
	uc := &mockUC{}
	h := New(uc)
	r := routerWithUser(h, 1)

	req := httptest.NewRequest(http.MethodGet, "/api/files/NaN", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status got %d want %d", w.Code, http.StatusBadRequest)
	}
}

func TestDownload_Unauthorized(t *testing.T) {
	uc := &mockUC{}
	h := New(uc)
	r := routerNoUser(h)

	req := httptest.NewRequest(http.MethodGet, "/api/files/1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status got %d want %d", w.Code, http.StatusUnauthorized)
	}
}

// ---- TESTS: Delete ----

func TestDelete_Success(t *testing.T) {
	uc := &mockUC{
		DeleteFn: func(userID, id int64) error {
			if userID != 5 || id != 7 {
				t.Fatalf("bad Delete args: uid=%d id=%d", userID, id)
			}
			return nil
		},
	}
	h := New(uc)
	r := routerWithUser(h, 5)

	req := httptest.NewRequest(http.MethodDelete, "/api/files/7", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("status got %d want %d; body=%s", w.Code, http.StatusNoContent, w.Body.String())
	}
	if uc.calls.Delete != 1 {
		t.Fatalf("usecase.Delete calls=%d", uc.calls.Delete)
	}
}

func TestDelete_NotFound(t *testing.T) {
	uc := &mockUC{DeleteFn: func(int64, int64) error { return customError.ErrNotFoundEntity }}
	h := New(uc)
	r := routerWithUser(h, 1)

	req := httptest.NewRequest(http.MethodDelete, "/api/files/77", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("status got %d want %d", w.Code, http.StatusNotFound)
	}
}

func TestDelete_BadID(t *testing.T) {
	uc := &mockUC{}
	h := New(uc)
	r := routerWithUser(h, 1)

	req := httptest.NewRequest(http.MethodDelete, "/api/files/abc", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status got %d want %d", w.Code, http.StatusBadRequest)
	}
}

func TestDelete_Unauthorized(t *testing.T) {
	uc := &mockUC{}
	h := New(uc)
	r := routerNoUser(h)

	req := httptest.NewRequest(http.MethodDelete, "/api/files/1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status got %d want %d", w.Code, http.StatusUnauthorized)
	}
}
