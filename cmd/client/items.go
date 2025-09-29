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

// ----- list / get / update / delete -----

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

// ----- add: login / text / card / binary -----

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
		// тривиальный шорткат: можно позволить пустой data,
		// но лучше подсказать минимальное поле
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
