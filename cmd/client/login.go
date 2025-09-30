// Package main реализует подкоманду CLI-клиента GophKeeper для входа пользователя.
// Команда `gk login` запрашивает пароль без эха, выполняет запрос к серверу,
// получает JWT и сохраняет его в конфигурации CLI (~/.gophkeeper/config.json)
// вместе с базовым URL и именем пользователя.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/SiyovushAbdulloev/gopher_keeper/internal/client/api"
	"github.com/SiyovushAbdulloev/gopher_keeper/internal/client/config"
	"golang.org/x/term"
)

// cmdLogin обрабатывает команду `gk login`.
// Флаги:
//
//	--base      — базовый URL сервера (например, http://localhost:8080)
//	--username  — имя пользователя
//
// Процедура:
//  1. Запрашивает пароль в терминале (без отображения символов).
//  2. Выполняет POST /api/login, получает JWT.
//  3. Сохраняет BaseURL, Username и Token в конфиг CLI.
func cmdLogin(args []string) {
	fs := flag.NewFlagSet("login", flag.ExitOnError)
	base := fs.String("base", "", "Base URL (e.g. http://localhost:8080)")
	user := fs.String("username", "", "Username")
	_ = fs.Parse(args)

	if *user == "" {
		log.Fatal("username is required")
	}

	fmt.Print("Password: ")
	pwBytes, _ := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	pw := string(pwBytes)

	cfg, _ := config.Load()
	if *base != "" {
		cfg.BaseURL = *base
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = "http://localhost:8080"
	}

	API := api.NewAPI(cfg.BaseURL, "")
	tok, err := API.Login(*user, pw)
	if err != nil {
		log.Fatalf("login failed: %v", err)
	}
	cfg.Token = tok
	cfg.Username = *user
	if err := config.Save(cfg); err != nil {
		log.Fatalf("save config: %v", err)
	}
	fmt.Println("Logged in.")
}
