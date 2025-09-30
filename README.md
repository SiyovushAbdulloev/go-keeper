# GophKeeper — менеджер паролей (CLI + сервер)

Клиент-серверная система для безопасного хранения логинов/паролей, текстов, банковских карт и бинарных данных, с синхронизацией между несколькими клиентами одного пользователя.

## Возможности

- Регистрация / логин (JWT в cookie `Authorization`)
- CRUD для четырёх типов элементов:
    - `login` — пары логин/пароль
    - `text` — произвольный текст (`data.content`)
    - `card` — банковская карта (`number`, `exp_month`, `exp_year`, опц. `holder`)
    - `binary` — ссылка на загруженный файл (`file_id`)
- Хранение файлов в БД (имя, размер, sha256, контент)
- Синхронизация:
    - `sync pull` — дельта изменений с момента `last_sync`
    - `sync push` — пакет изменений (create/update/delete) с оптимистичной блокировкой по `updated_at`
- CLI (Windows / Linux / macOS): команды `register`, `login`, `items`, `files`, `sync`

---

## Требования

- Go 1.21+
- PostgreSQL 13+
- (опционально) [pressly/goose](https://github.com/pressly/goose) для ручного запуска миграций

Пример DSN:
postgres://postgres:postgres@localhost:5432/keeper


---

## Быстрый старт

### 1) Переменные окружения / флаги

Сервер читает:
- `ADDRESS` — адрес HTTP-сервера (иначе флаг `-a`, по умолчанию `localhost:8080`)
- `DATABASE_DSN` — строка подключения к БД (иначе флаг `-d`)

Пример:
```bash
export DATABASE_DSN='postgres://postgres:postgres@localhost:5432/keeper?sslmode=disable'
export ADDRESS=':8080'
```

### 2) Миграции

Сервер **сам** запускает `goose up` при старте, если задан `DATABASE_DSN`.

Ручной запуск (по желанию):
```bash
go install github.com/pressly/goose/v3/cmd/goose@latest

# вверх
goose -dir ./migrations postgres "$DATABASE_DSN" up
# вниз (откат)
goose -dir ./migrations postgres "$DATABASE_DSN" down
```

### 3) Запуск сервера

```bash
# с флагами
go run ./cmd/server -a :8080 -d "$DATABASE_DSN"

# или собрать бинарник
go build -o server ./cmd/server
./server -a :8080 -d "$DATABASE_DSN"
```

## CLI — сборка и конфигурация

### Сборка клиента (без Makefile)
```bash
# c версией и датой сборки
go build -o gk -ldflags "-X main.version=$(git describe --tags --always 2>/dev/null || echo dev) -X main.buildDate=$(date -u +%FT%TZ)" ./cmd/client

# простой вариант
go build -o gk ./cmd/client
```

## Кросс-сборка (примеры)

```bash
GOOS=linux   GOARCH=amd64  go build -o gk-linux-amd64   ./cmd/client
GOOS=darwin  GOARCH=arm64  go build -o gk-darwin-arm64  ./cmd/client
GOOS=windows GOARCH=amd64  go build -o gk.exe           ./cmd/client
```


## Проверка версии (если реализовано)

```bash
./gk version      # или
./gk -version     # или
./gk --version
```


## Конфиг клиента

### Файл хранится по пути ~/.gophkeeper/config.json:

```bash
{
  "base_url": "http://localhost:8080",
  "token": "JWT...",
  "username": "user",
  "last_sync": "2025-09-30T09:00:00Z"
}

```

