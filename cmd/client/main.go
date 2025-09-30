package main

import (
	"fmt"
	"os"
)

var (
	version   = "dev"
	buildDate = "unknown"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(2)
	}

	switch os.Args[1] {
	case "version", "--version", "-v":
		fmt.Printf("gk %s (build %s)\n", version, buildDate)
	case "login":
		cmdLogin(os.Args[2:])
	case "register":
		cmdRegister(os.Args[2:])
	case "items":
		cmdItems(os.Args[2:])
	case "files":
		cmdFiles(os.Args[2:])
	case "sync":
		cmdSync(os.Args[2:])
	default:
		printUsage()
		os.Exit(2)
	}
}

func printUsage() {
	fmt.Println(`GophKeeper CLI

Usage:
  gk version
  gk login --base http://localhost:8080 --username <u>
  gk items list [--base URL] [--type login|text|card|binary] [--q Q] [--page N] [--limit N]
  gk items add login --base URL --title TITLE --login USER --password PASS
  gk files upload --base URL --path PATH [--name NAME]
  gk files download --base URL --id FILE_ID --out PATH

'--base' можно один раз указать в login — сохранится в конфиге.`)
}
