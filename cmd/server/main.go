package main

import (
	"github.com/SiyovushAbdulloev/gopher_keeper/config"
	"github.com/SiyovushAbdulloev/gopher_keeper/internal/app"
)

func main() {
	cf, err := config.New()
	if err != nil {
		panic(err)
	}

	app.Main(cf)
}
