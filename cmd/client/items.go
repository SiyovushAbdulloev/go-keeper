// Package main реализует подкоманды CLI-клиента GophKeeper,
// связанные с управлением элементами хранилища (items):
// создание, чтение, обновление, удаление, а также фильтрацию/поиск.
// Команды используют базовый URL и токен авторизации из конфигурации CLI.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/SiyovushAbdulloev/gopher_keeper/internal/client/api"
	"github.com/SiyovushAbdulloev/gopher_keeper/internal/client/config"
)

// cmdItems — роутер подкоманд раздела `items`.
// Поддерживаемые подкоманды:
//   - list     — список элементов с фильтрами/пагинацией
//   - get      — получение одного элемента по ID
//   - update   — обновление полей элемента
//   - del|rm   — удаление элемента
//   - add      — создание элемента одного из типов: login|text|card|binary
func cmdItems(args []string) {
	if len(args) == 0 {
		usageItems()
		os.Exit(2)
	}
	switch args[0] {
	case "list":
		itemsList(args[1:])
	case "get":
		itemsGet(args[1:])
	case "update":
		itemsUpdate(args[1:])
	case "del", "delete", "rm":
		itemsDelete(args[1:])
	case "add":
		if len(args) < 2 {
			usageItems()
			os.Exit(2)
		}
		switch args[1] {
		case "login":
			itemsAddLogin(args[2:])
		case "text":
			itemsAddText(args[2:])
		case "card":
			itemsAddCard(args[2:])
		case "binary":
			itemsAddBinary(args[2:])
		default:
			log.Fatalf("unknown add type: %s", args[1])
		}
	default:
		usageItems()
		os.Exit(2)
	}
}

// usageItems печатает справку по подкомандам раздела `items`.
func usageItems() {
	fmt.Println(`Usage:
  gk items list [--base URL] [--type login|text|card|binary] [--q Q] [--page N] [--limit N]
  gk items get --base URL --id ID
  gk items update --base URL --id ID --title TITLE [--meta-json '{}'] [--data-json '{}'] [--file-id N]
  gk items del --base URL --id ID

  gk items add login  --base URL --title TITLE --login USER --password PASS [--meta-json '{}']
  gk items add text   --base URL --title TITLE [--data-json '{"content":"..."}'] [--meta-json '{}']
  gk items add card   --base URL --title TITLE --number N --exp-month M --exp-year Y [--holder NAME] [--meta-json '{}']
  gk items add binary --base URL --title TITLE --file-id ID [--meta-json '{}']`)
}

// loadAPI читает конфигурацию CLI, при необходимости переопределяет base URL,
// и возвращает HTTP-клиента API с установленным токеном (cookie Authorization).
// Если токен отсутствует — завершает программу с ошибкой.
func loadAPI(baseOverride string) *api.API {
	cfg, _ := config.Load()
	if baseOverride != "" {
		cfg.BaseURL = baseOverride
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = "http://localhost:8080"
	}
	if cfg.Token == "" {
		log.Fatal("not logged in (run: gk login ...)")
	}
	return api.NewAPI(cfg.BaseURL, cfg.Token)
}

// parseJSONMap парсит строку в JSON-объект вида map[string]any.
// Пустая строка интерпретируется как пустой объект {}.
func parseJSONMap(s string) (map[string]any, error) {
	if s == "" {
		return map[string]any{}, nil
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		return nil, err
	}
	return m, nil
}

// itemsList обрабатывает команду `gk items list`.
// Поддерживает фильтры: type, q (поиск по заголовку), пагинацию page/limit.
// Выводит список элементов строками: "#<id> [<type>] <title>".
func itemsList(args []string) {
	fs := flag.NewFlagSet("items list", flag.ExitOnError)
	base := fs.String("base", "", "")
	typ := fs.String("type", "", "")
	q := fs.String("q", "", "")
	page := fs.Int("page", 1, "")
	lim := fs.Int("limit", 50, "")
	_ = fs.Parse(args)

	API := loadAPI(*base)
	items, err := API.ItemsList(*typ, *q, *page, *lim)
	if err != nil {
		log.Fatalf("list: %v", err)
	}
	for _, it := range items {
		fmt.Printf("#%v [%v] %v\n", it["id"], it["type"], it["title"])
	}
}

// itemsGet обрабатывает команду `gk items get`.
// Требует флага --id. Печатает элемент в формате JSON (pretty).
func itemsGet(args []string) {
	fs := flag.NewFlagSet("items get", flag.ExitOnError)
	base := fs.String("base", "", "")
	idStr := fs.String("id", "", "")
	_ = fs.Parse(args)
	if *idStr == "" {
		log.Fatal("--id is required")
	}
	id, err := strconv.ParseInt(*idStr, 10, 64)
	if err != nil {
		log.Fatalf("invalid --id: %v", err)
	}

	API := loadAPI(*base)
	it, err := API.ItemsGet(id)
	if err != nil {
		log.Fatalf("get: %v", err)
	}
	b, _ := json.MarshalIndent(it, "", "  ")
	fmt.Println(string(b))
}

// itemsUpdate обрабатывает команду `gk items update`.
// Требует --id и --title. Поддерживает обновление meta, data и file_id.
// Пример: --meta-json '{"site":"x"}' --data-json '{"content":"..."}'.
func itemsUpdate(args []string) {
	fs := flag.NewFlagSet("items update", flag.ExitOnError)
	base := fs.String("base", "", "")
	idStr := fs.String("id", "", "")
	title := fs.String("title", "", "")
	metaJSON := fs.String("meta-json", "", "")
	dataJSON := fs.String("data-json", "", "")
	fileID := fs.Int64("file-id", 0, "")
	_ = fs.Parse(args)
	if *idStr == "" || *title == "" {
		log.Fatal("--id and --title are required")
	}
	id, err := strconv.ParseInt(*idStr, 10, 64)
	if err != nil {
		log.Fatalf("invalid --id: %v", err)
	}

	meta, err := parseJSONMap(*metaJSON)
	if err != nil {
		log.Fatalf("--meta-json: %v", err)
	}
	data, err := parseJSONMap(*dataJSON)
	if err != nil {
		log.Fatalf("--data-json: %v", err)
	}

	body := map[string]any{
		"title": *title,
		"meta":  meta,
	}
	if len(data) > 0 {
		body["data"] = data
	}
	if *fileID > 0 {
		body["file_id"] = *fileID
	}

	API := loadAPI(*base)
	if err := API.ItemsUpdate(id, body); err != nil {
		log.Fatalf("update: %v", err)
	}
	fmt.Println("ok")
}

// itemsDelete обрабатывает команду `gk items del`/`delete`/`rm`.
// Требует --id. При успехе печатает "deleted".
func itemsDelete(args []string) {
	fs := flag.NewFlagSet("items del", flag.ExitOnError)
	base := fs.String("base", "", "")
	idStr := fs.String("id", "", "")
	_ = fs.Parse(args)
	if *idStr == "" {
		log.Fatal("--id is required")
	}
	id, err := strconv.ParseInt(*idStr, 10, 64)
	if err != nil {
		log.Fatalf("invalid --id: %v", err)
	}

	API := loadAPI(*base)
	if err := API.ItemsDelete(id); err != nil {
		log.Fatalf("delete: %v", err)
	}
	fmt.Println("deleted")
}

// itemsAddLogin обрабатывает команду `gk items add login`.
// Требует: --title, --login, --password. Поддерживает meta через --meta-json.
func itemsAddLogin(args []string) {
	fs := flag.NewFlagSet("items add login", flag.ExitOnError)
	base := fs.String("base", "", "")
	title := fs.String("title", "", "")
	login := fs.String("login", "", "")
	pass := fs.String("password", "", "")
	metaJSON := fs.String("meta-json", "", "")
	_ = fs.Parse(args)

	if *title == "" || *login == "" || *pass == "" {
		log.Fatal("--title, --login, --password required")
	}
	meta, err := parseJSONMap(*metaJSON)
	if err != nil {
		log.Fatalf("--meta-json: %v", err)
	}

	API := loadAPI(*base)
	body := map[string]any{
		"type":  "login",
		"title": *title,
		"meta":  meta,
		"data":  map[string]any{"login": *login, "password": *pass},
	}
	id, err := API.ItemsCreate(body)
	if err != nil {
		log.Fatalf("add login: %v", err)
	}
	fmt.Printf("created item id=%d\n", id)
}

// itemsAddText обрабатывает команду `gk items add text`.
// Требует: --title. Содержимое передаётся в --data-json (например {"content":"..."}).
// Meta можно задать через --meta-json.
func itemsAddText(args []string) {
	fs := flag.NewFlagSet("items add text", flag.ExitOnError)
	base := fs.String("base", "", "")
	title := fs.String("title", "", "")
	dataJSON := fs.String("data-json", "", "") // например {"content":"..."}
	metaJSON := fs.String("meta-json", "", "")
	_ = fs.Parse(args)

	if *title == "" {
		log.Fatal("--title required")
	}
	meta, err := parseJSONMap(*metaJSON)
	if err != nil {
		log.Fatalf("--meta-json: %v", err)
	}
	data, err := parseJSONMap(*dataJSON)
	if err != nil {
		log.Fatalf("--data-json: %v", err)
	}

	if len(data) == 0 {
		// Шорткат: если не указали data, создадим пустое поле content.
		data = map[string]any{"content": ""}
	}

	API := loadAPI(*base)
	body := map[string]any{
		"type":  "text",
		"title": *title,
		"meta":  meta,
		"data":  data,
	}
	id, err := API.ItemsCreate(body)
	if err != nil {
		log.Fatalf("add text: %v", err)
	}
	fmt.Printf("created item id=%d\n", id)
}

// itemsAddCard обрабатывает команду `gk items add card`.
// Требует: --title, --number, --exp-month, --exp-year.
// Дополнительно: --holder, --meta-json.
func itemsAddCard(args []string) {
	fs := flag.NewFlagSet("items add card", flag.ExitOnError)
	base := fs.String("base", "", "")
	title := fs.String("title", "", "")
	number := fs.String("number", "", "")
	expM := fs.Int("exp-month", 0, "")
	expY := fs.Int("exp-year", 0, "")
	holder := fs.String("holder", "", "")
	metaJSON := fs.String("meta-json", "", "")
	_ = fs.Parse(args)

	if *title == "" || *number == "" || *expM == 0 || *expY == 0 {
		log.Fatal("--title, --number, --exp-month, --exp-year required")
	}
	meta, err := parseJSONMap(*metaJSON)
	if err != nil {
		log.Fatalf("--meta-json: %v", err)
	}

	data := map[string]any{
		"number":    *number,
		"exp_month": *expM,
		"exp_year":  *expY,
	}
	if *holder != "" {
		data["holder"] = *holder
	}

	API := loadAPI(*base)
	body := map[string]any{
		"type":  "card",
		"title": *title,
		"meta":  meta,
		"data":  data,
	}
	id, err := API.ItemsCreate(body)
	if err != nil {
		log.Fatalf("add card: %v", err)
	}
	fmt.Printf("created item id=%d\n", id)
}

// itemsAddBinary обрабатывает команду `gk items add binary`.
// Требует: --title и --file-id (идентификатор ранее загруженного файла).
// Метаданные можно передать через --meta-json.
func itemsAddBinary(args []string) {
	fs := flag.NewFlagSet("items add binary", flag.ExitOnError)
	base := fs.String("base", "", "")
	title := fs.String("title", "", "")
	fileID := fs.Int64("file-id", 0, "")
	metaJSON := fs.String("meta-json", "", "")
	_ = fs.Parse(args)

	if *title == "" || *fileID == 0 {
		log.Fatal("--title and --file-id required")
	}
	meta, err := parseJSONMap(*metaJSON)
	if err != nil {
		log.Fatalf("--meta-json: %v", err)
	}

	API := loadAPI(*base)
	body := map[string]any{
		"type":    "binary",
		"title":   *title,
		"meta":    meta,
		"file_id": *fileID,
	}
	id, err := API.ItemsCreate(body)
	if err != nil {
		log.Fatalf("add binary: %v", err)
	}
	fmt.Printf("created item id=%d\n", id)
}
