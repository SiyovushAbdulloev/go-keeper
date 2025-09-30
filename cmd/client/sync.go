// Package main реализует подкоманды CLI-клиента GophKeeper,
// связанные с синхронизацией данных между клиентом и сервером.
// Команды:
//   - `gk sync pull` — тянет дельту изменений с момента последней метки (last_sync)
//   - `gk sync push` — отправляет пакет локальных операций (create/update/delete)
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io/ioutil"
	"log"
	"os"

	"github.com/SiyovushAbdulloev/gopher_keeper/internal/client/api"
	"github.com/SiyovushAbdulloev/gopher_keeper/internal/client/config"
)

// cmdSync — роутер раздела `sync`, перенаправляет на подкоманды pull/push.
func cmdSync(args []string) {
	if len(args) == 0 {
		usageSync()
		os.Exit(2)
	}
	switch args[0] {
	case "pull":
		syncPull(args[1:])
	case "push":
		syncPush(args[1:])
	default:
		usageSync()
		os.Exit(2)
	}
}

// usageSync печатает справку по доступным подкомандам синхронизации.
func usageSync() {
	fmt.Println(`Usage:
  gk sync pull [--base URL]
  gk sync push [--base URL] --ops ./ops.json

ops.json пример:
{
  "ops": [
    { "type":"text", "title":"note", "meta":{}, "data":{"content":"hi"} },
    { "id": 42, "title":"new title", "meta":{}, "data":{"content":"upd"}, "client_updated_at":"2025-09-30T10:00:00Z" },
    { "id": 99, "deleted": true, "client_updated_at":"2025-09-30T10:05:00Z" }
  ]
}`)
}

// loadAPIWithCfg загружает конфигурацию CLI, применяет переопределение base URL,
// проверяет наличие токена и возвращает инициализированный API-клиент и текущий конфиг.
func loadAPIWithCfg(baseOverride string) (*api.API, config.Config) {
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
	return api.NewAPI(cfg.BaseURL, cfg.Token), cfg
}

// syncPull обрабатывает команду `gk sync pull`.
// Делает GET /api/sync/pull с параметром since = cfg.LastSync,
// печатает server_time и количество изменений, затем обновляет cfg.LastSync.
func syncPull(args []string) {
	fs := flag.NewFlagSet("sync pull", flag.ExitOnError)
	base := fs.String("base", "", "")
	_ = fs.Parse(args)

	api, cfg := loadAPIWithCfg(*base)

	resp, err := api.SyncPull(cfg.LastSync)
	if err != nil {
		log.Fatalf("pull: %v", err)
	}

	// печать краткой сводки
	fmt.Printf("server_time: %s\n", resp.ServerTime)
	fmt.Printf("changes: %d item(s)\n", len(resp.Items))

	// сохраняем новую метку
	cfg.LastSync = resp.ServerTime
	if err := config.Save(cfg); err != nil {
		log.Fatalf("save config: %v", err)
	}
}

// syncPush обрабатывает команду `gk sync push`.
// Читает JSON-файл с массивом операций (ops), отправляет POST /api/sync/push,
// и печатает отформатированный результат (включая статусы created/ok/conflict/not_found).
func syncPush(args []string) {
	fs := flag.NewFlagSet("sync push", flag.ExitOnError)
	base := fs.String("base", "", "")
	opsPath := fs.String("ops", "", "path to ops.json")
	_ = fs.Parse(args)
	if *opsPath == "" {
		log.Fatal("--ops is required")
	}

	api, _ := loadAPIWithCfg(*base)

	b, err := ioutil.ReadFile(*opsPath)
	if err != nil {
		log.Fatalf("read ops: %v", err)
	}

	var wrapper struct {
		Ops []map[string]any `json:"ops"`
	}
	if err := json.Unmarshal(b, &wrapper); err != nil {
		log.Fatalf("parse ops: %v", err)
	}
	out, err := api.SyncPush(wrapper.Ops)
	if err != nil {
		log.Fatalf("push: %v", err)
	}

	enc, _ := json.MarshalIndent(out, "", "  ")
	fmt.Println(string(enc))
}
