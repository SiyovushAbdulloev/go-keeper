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

func cmdRegister(args []string) {
	fs := flag.NewFlagSet("register", flag.ExitOnError)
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
	tok, err := API.Register(*user, pw)
	if err != nil {
		log.Fatalf("register failed: %v", err)
	}

	cfg.Token = tok
	cfg.Username = *user
	if err := config.Save(cfg); err != nil {
		log.Fatalf("save config: %v", err)
	}
	fmt.Println("Registered and logged in.")
}
