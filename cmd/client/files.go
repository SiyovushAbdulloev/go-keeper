// Package main реализует подкоманды CLI-клиента GophKeeper,
// связанные с операциями над файлами: загрузка (upload) и скачивание (download).
// Команды обращаются к серверному API, используя сохранённый токен авторизации
// (cookie Authorization), и базовый URL из конфигурации CLI.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
)

// cmdFiles — роутер подкоманд раздела `files`.
// Поддерживаются подкоманды:
//   - upload   — загрузка файла (multipart) на сервер, выводит file_id
//   - download — скачивание файла по ID в указанный путь
func cmdFiles(args []string) {
	if len(args) == 0 {
		usageFiles()
		os.Exit(2)
	}
	switch args[0] {
	case "upload":
		filesUpload(args[1:])
	case "download":
		filesDownload(args[1:])
	default:
		usageFiles()
		os.Exit(2)
	}
}

// usageFiles печатает справку по подкомандам раздела `files`.
func usageFiles() {
	fmt.Println(`Usage:
  gk files upload --base URL --path PATH [--name NAME]
  gk files download --base URL --id FILE_ID --out PATH`)
}

// filesUpload обрабатывает команду `gk files upload`.
// Флаги:
//
//	--base  — переопределяет базовый URL (если не указан, берётся из конфига)
//	--path  — путь к локальному файлу (обязательно)
//	--name  — имя файла, под которым он будет сохранён на сервере (по умолчанию — basename из --path)
//
// По завершении печатает: "file_id=<ID>".
func filesUpload(args []string) {
	fs := flag.NewFlagSet("files upload", flag.ExitOnError)
	base := fs.String("base", "", "")
	path := fs.String("path", "", "")
	name := fs.String("name", "", "")
	_ = fs.Parse(args)
	if *path == "" {
		log.Fatal("--path is required")
	}

	api := loadAPI(*base)
	id, err := api.FileUpload(*path, *name)
	if err != nil {
		log.Fatalf("upload: %v", err)
	}
	fmt.Printf("file_id=%d\n", id)
}

// filesDownload обрабатывает команду `gk files download`.
// Флаги:
//
//	--base — переопределяет базовый URL
//	--id   — идентификатор файла на сервере (обязательно)
//	--out  — путь, куда сохранить скачанный файл (обязательно)
//
// По завершении печатает путь сохранения.
func filesDownload(args []string) {
	fs := flag.NewFlagSet("files download", flag.ExitOnError)
	base := fs.String("base", "", "")
	idStr := fs.String("id", "", "")
	out := fs.String("out", "", "")
	_ = fs.Parse(args)
	if *idStr == "" || *out == "" {
		log.Fatal("--id and --out are required")
	}
	id, err := strconv.ParseInt(*idStr, 10, 64)
	if err != nil {
		log.Fatalf("invalid --id: %v", err)
	}

	api := loadAPI(*base)
	if err := api.FileDownload(id, *out); err != nil {
		log.Fatalf("download: %v", err)
	}
	fmt.Println("saved to", *out)
}
