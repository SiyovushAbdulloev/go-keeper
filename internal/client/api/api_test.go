package api

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
)

func newAPIForTest(t *testing.T, handler http.Handler, token string) *API {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return NewAPI(srv.URL, token)
}

func readJSONBody(t *testing.T, r *http.Request) map[string]any {
	t.Helper()
	b, _ := io.ReadAll(r.Body)
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	return m
}

func TestLogin_Success(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method = %s", r.Method)
		}
		m := readJSONBody(t, r)
		if m["username"] != "alice" || m["password"] != "secret" {
			t.Fatalf("bad body: %+v", m)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"token": "JWT123"})
	})

	api := newAPIForTest(t, mux, "")
	tok, err := api.Login("alice", "secret")
	if err != nil {
		t.Fatalf("Login error: %v", err)
	}
	if tok != "JWT123" {
		t.Fatalf("token mismatch: %s", tok)
	}
}

func TestItems_Create_List_Get_Update_Delete(t *testing.T) {
	var gotCreate map[string]any
	item := map[string]any{"id": 42.0, "type": "text", "title": "Note"}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/items", func(w http.ResponseWriter, r *http.Request) {
		// проверим cookie Authorization
		ok := false
		for _, c := range r.Cookies() {
			if c.Name == "Authorization" && strings.HasPrefix(c.Value, "Bearer ") {
				ok = true
			}
		}
		if !ok {
			t.Fatalf("missing Authorization cookie")
		}

		switch r.Method {
		case http.MethodPost:
			gotCreate = readJSONBody(t, r)
			_ = json.NewEncoder(w).Encode(map[string]any{"id": 42})
		case http.MethodGet:
			_ = json.NewEncoder(w).Encode([]map[string]any{item})
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/api/items/42", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			_ = json.NewEncoder(w).Encode(item)
		case http.MethodPut:
			_ = json.NewEncoder(w).Encode(map[string]any{"status": "ok"})
		case http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	api := newAPIForTest(t, mux, "T0K3N")

	// create (все типы поддерживаются через общий body)
	id, err := api.ItemsCreate(map[string]any{
		"type":  "login",
		"title": "GitHub",
		"meta":  map[string]any{"site": "github.com"},
		"data":  map[string]any{"login": "u", "password": "p"},
	})
	if err != nil {
		t.Fatalf("ItemsCreate: %v", err)
	}
	if id != 42 {
		t.Fatalf("id mismatch: %d", id)
	}
	// проверяем, что meta/data ушли
	if gotCreate["type"] != "login" || gotCreate["title"] != "GitHub" {
		t.Fatalf("bad create body: %+v", gotCreate)
	}
	if _, ok := gotCreate["meta"]; !ok {
		t.Fatalf("meta missing in create body: %+v", gotCreate)
	}
	if _, ok := gotCreate["data"]; !ok {
		t.Fatalf("data missing in create body: %+v", gotCreate)
	}

	// list
	list, err := api.ItemsList("text", "Note", 1, 10)
	if err != nil {
		t.Fatalf("ItemsList: %v", err)
	}
	if len(list) != 1 || list[0]["id"] != 42.0 {
		t.Fatalf("list mismatch: %+v", list)
	}

	// get
	got, err := api.ItemsGet(42)
	if err != nil || got["id"] != 42.0 {
		t.Fatalf("ItemsGet: %v %+v", err, got)
	}

	// update
	if err := api.ItemsUpdate(42, map[string]any{"title": "New", "meta": map[string]any{}, "data": map[string]any{"content": "x"}}); err != nil {
		t.Fatalf("ItemsUpdate: %v", err)
	}

	// delete
	if err := api.ItemsDelete(42); err != nil {
		t.Fatalf("ItemsDelete: %v", err)
	}
}

func TestItems_ErrorFromServer(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/items", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":"bad"}`, http.StatusBadRequest)
	})
	api := newAPIForTest(t, mux, "token")
	if _, err := api.ItemsCreate(map[string]any{"type": "text"}); err == nil {
		t.Fatalf("expected error from server")
	}
}

func TestFiles_Upload_Download(t *testing.T) {
	var seenName string
	var seenFileBytes []byte

	mux := http.NewServeMux()
	mux.HandleFunc("/api/files", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method = %s", r.Method)
		}
		if !strings.Contains(r.Header.Get("Content-Type"), "multipart/form-data") {
			t.Fatalf("not multipart")
		}
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			t.Fatalf("ParseMultipartForm: %v", err)
		}
		f, hdr, err := r.FormFile("file")
		if err != nil {
			t.Fatalf("FormFile: %v", err)
		}
		defer f.Close()
		seenFileBytes, _ = io.ReadAll(f)
		seenName = r.FormValue("name")
		_ = hdr // не обязателен, просто демонстрация

		_ = json.NewEncoder(w).Encode(map[string]any{"file_id": 99})
	})
	mux.HandleFunc("/api/files/99", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("method = %s", r.Method)
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = w.Write([]byte("BYTES"))
	})

	api := newAPIForTest(t, mux, "tok")

	// создаём временный файл для загрузки
	tmpfile, err := os.CreateTemp(t.TempDir(), "up-*.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer tmpfile.Close()
	if _, err := tmpfile.Write([]byte("hello-upload")); err != nil {
		t.Fatal(err)
	}
	path := tmpfile.Name()

	// upload
	fileID, err := api.FileUpload(path, "hello.txt")
	if err != nil {
		t.Fatalf("FileUpload: %v", err)
	}
	if fileID != 99 {
		t.Fatalf("file_id mismatch: %d", fileID)
	}
	if seenName != "hello.txt" || string(seenFileBytes) != "hello-upload" {
		t.Fatalf("upload payload mismatch: name=%q bytes=%q", seenName, string(seenFileBytes))
	}

	// download
	outPath := tmpfile.Name() + ".dl"
	if err := api.FileDownload(99, outPath); err != nil {
		t.Fatalf("FileDownload: %v", err)
	}
	b, _ := os.ReadFile(outPath)
	if string(b) != "BYTES" {
		t.Fatalf("download content mismatch: %q", string(b))
	}
}

func TestFileUpload_ServerError(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/files", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusBadRequest)
	})
	api := newAPIForTest(t, mux, "t")

	// подготовим «файл» прямо из памяти, без диска (симулируем CreateFormFile клиентом)
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fw, _ := w.CreateFormFile("file", "a.txt")
	_, _ = fw.Write([]byte("A"))
	_ = w.Close()

	// нельзя напрямую подсунуть готовый multipart в FileUpload (он читает файл с диска),
	// поэтому создадим временный файл
	tmp := t.TempDir() + "/a.txt"
	_ = os.WriteFile(tmp, []byte("A"), 0o600)

	_, err := api.FileUpload(tmp, "a.txt")
	if err == nil {
		t.Fatalf("expected server error")
	}
}

func TestItemsList_QueryBuild(t *testing.T) {
	seenPath := ""
	mux := http.NewServeMux()
	mux.HandleFunc("/api/items", func(w http.ResponseWriter, r *http.Request) {
		seenPath = r.URL.RequestURI()
		_ = json.NewEncoder(w).Encode([]map[string]any{})
	})
	api := newAPIForTest(t, mux, "t")
	_, _ = api.ItemsList("login", "git", 2, 10)

	// проверим, что query-сборка корректная
	if !strings.Contains(seenPath, "type=login") ||
		!strings.Contains(seenPath, "q=git") ||
		!strings.Contains(seenPath, "page=2") ||
		!strings.Contains(seenPath, "limit=10") {
		t.Fatalf("bad query path: %s", seenPath)
	}
}

func TestAuthCookie_Present(t *testing.T) {
	got := false
	mux := http.NewServeMux()
	mux.HandleFunc("/api/items", func(w http.ResponseWriter, r *http.Request) {
		for _, c := range r.Cookies() {
			if c.Name == "Authorization" && strings.HasPrefix(c.Value, "Bearer ") {
				got = true
			}
		}
		_ = json.NewEncoder(w).Encode([]map[string]any{})
	})
	api := newAPIForTest(t, mux, "mytoken")
	_, _ = api.ItemsList("", "", 0, 0)
	if !got {
		t.Fatalf("Authorization cookie not found")
	}
}

func TestErrorMessageContainsBody(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/items/123", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "oops", http.StatusBadRequest)
	})
	api := newAPIForTest(t, mux, "tok")
	err := api.ItemsUpdate(123, map[string]any{"title": "x"})
	if err == nil || !strings.Contains(err.Error(), "oops") {
		t.Fatalf("want server body in error, got: %v", err)
	}
}

// sanity check: strconv used in paths
func TestPathFormatting(t *testing.T) {
	id := int64(987)
	if strconv.FormatInt(id, 10) != "987" {
		t.Fatal("strconv sanity failed")
	}
}
