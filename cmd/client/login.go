package main

import (
	"flag"
	"fmt"
	"github.com/SiyovushAbdulloev/gopher_keeper/internal/client/api"
	"log"

	"github.com/SiyovushAbdulloev/gopher_keeper/internal/client/config"
	"golang.org/x/term"
	"os"
)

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
