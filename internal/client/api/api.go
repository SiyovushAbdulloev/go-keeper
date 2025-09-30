// Package api содержит примитивный HTTP-клиент для GophKeeper.
package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
)

// API — тонкая обёртка над HTTP для обращения к серверу GophKeeper.
// Токен передаётся в cookie Authorization.
type API struct {
	BaseURL string
	Token   string // шлём как cookie Authorization
}

// PullResponse — ответ /api/sync/pull.
type PullResponse struct {
	ServerTime string           `json:"server_time"`
	Items      []map[string]any `json:"items"`
}

func NewAPI(base, token string) *API { return &API{BaseURL: trimSlash(base), Token: token} }

func trimSlash(s string) string {
	for len(s) > 0 && s[len(s)-1] == '/' {
		s = s[:len(s)-1]
	}
	return s
}

func (a *API) doJSON(method, path string, reqBody any, respOut any) error {
	var body io.Reader
	if reqBody != nil {
		b, _ := json.Marshal(reqBody)
		body = bytes.NewBuffer(b)
	}
	req, err := http.NewRequest(method, a.BaseURL+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if a.Token != "" {
		req.AddCookie(&http.Cookie{Name: "Authorization", Value: "Bearer " + a.Token, Path: "/"})
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("%s %s: %s", method, path, string(b))
	}
	if respOut != nil {
		return json.NewDecoder(resp.Body).Decode(respOut)
	}
	return nil
}

func (a *API) doDownload(path string, out io.Writer) error {
	req, err := http.NewRequest(http.MethodGet, a.BaseURL+path, nil)
	if err != nil {
		return err
	}
	if a.Token != "" {
		req.AddCookie(&http.Cookie{Name: "Authorization", Value: "Bearer " + a.Token, Path: "/"})
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("GET %s: %s", path, string(b))
	}
	_, err = io.Copy(out, resp.Body)
	return err
}

// Login выполняет POST /api/login и возвращает JWT.
func (a *API) Login(username, password string) (token string, err error) {
	req := map[string]string{"username": username, "password": password}
	var resp struct {
		Token string `json:"token"`
	}
	if err := a.doJSON(http.MethodPost, "/api/login", req, &resp); err != nil {
		return "", err
	}
	return resp.Token, nil
}

// ItemsList запрашивает список элементов с фильтрами.
func (a *API) ItemsList(ty, q string, page, limit int) ([]map[string]any, error) {
	url := "/api/items?"
	if ty != "" {
		url += "type=" + ty + "&"
	}
	if q != "" {
		url += "q=" + q + "&"
	}
	if page > 0 {
		url += "page=" + strconv.Itoa(page) + "&"
	}
	if limit > 0 {
		url += "limit=" + strconv.Itoa(limit)
	}
	var resp []map[string]any
	if err := a.doJSON(http.MethodGet, url, nil, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// ItemsCreate создаёт элемент любого типа.
func (a *API) ItemsCreate(body map[string]any) (int64, error) {
	var out map[string]any
	if err := a.doJSON(http.MethodPost, "/api/items", body, &out); err != nil {
		return 0, err
	}
	idf, _ := out["id"].(float64)
	return int64(idf), nil
}

// ItemsGet возвращает элемент по ID.
func (a *API) ItemsGet(id int64) (map[string]any, error) {
	var out map[string]any
	if err := a.doJSON(http.MethodGet, "/api/items/"+strconv.FormatInt(id, 10), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ItemsUpdate обновляет элемент по ID.
func (a *API) ItemsUpdate(id int64, body map[string]any) error {
	return a.doJSON(http.MethodPut, "/api/items/"+strconv.FormatInt(id, 10), body, nil)
}

// ItemsDelete удаляет элемент по ID.
func (a *API) ItemsDelete(id int64) error {
	return a.doJSON(http.MethodDelete, "/api/items/"+strconv.FormatInt(id, 10), nil, nil)
}

// FileUpload загружает файл multipart'ом и возвращает file_id.
func (a *API) FileUpload(path, name string) (fileID int64, err error) {
	if name == "" {
		name = filepath.Base(path)
	}

	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fw, err := w.CreateFormFile("file", filepath.Base(path))
	if err != nil {
		return 0, err
	}
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	if _, err := io.Copy(fw, f); err != nil {
		return 0, err
	}
	_ = w.WriteField("name", name)
	_ = w.Close()

	req, err := http.NewRequest(http.MethodPost, a.BaseURL+"/api/files", &buf)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	if a.Token != "" {
		req.AddCookie(&http.Cookie{Name: "Authorization", Value: "Bearer " + a.Token, Path: "/"})
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return 0, fmt.Errorf("upload: %s", string(b))
	}
	var out struct {
		FileID float64 `json:"file_id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return 0, err
	}
	return int64(out.FileID), nil
}

// FileDownload скачивает файл в указанный путь.
func (a *API) FileDownload(fileID int64, outPath string) error {
	out, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer out.Close()
	return a.doDownload("/api/files/"+strconv.FormatInt(fileID, 10), out)
}

// SyncPull выполняет GET /api/sync/pull с since (RFC3339).
func (a *API) SyncPull(since string) (PullResponse, error) {
	path := "/api/sync/pull"
	if since != "" {
		path += "?since=" + url.QueryEscape(since)
	}
	var out PullResponse
	return out, a.doJSON(http.MethodGet, path, nil, &out)
}

// SyncPush выполняет POST /api/sync/push с набором операций.
func (a *API) SyncPush(ops []map[string]any) (map[string]any, error) {
	body := map[string]any{"ops": ops}
	var out map[string]any
	if err := a.doJSON(http.MethodPost, "/api/sync/push", body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Register выполняет POST /api/register и возвращает JWT.
func (a *API) Register(username, password string) (string, error) {
	req := map[string]string{"username": username, "password": password}
	var resp struct {
		Token string `json:"token"`
	}
	if err := a.doJSON(http.MethodPost, "/api/register", req, &resp); err != nil {
		return "", err
	}
	if resp.Token == "" {
		return "", fmt.Errorf("empty token in response")
	}
	return resp.Token, nil
}
