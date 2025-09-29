package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
)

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

func usageFiles() {
	fmt.Println(`Usage:
  gk files upload --base URL --path PATH [--name NAME]
  gk files download --base URL --id FILE_ID --out PATH`)
}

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
