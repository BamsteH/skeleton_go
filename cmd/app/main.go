package main

import (
	"context"
	"skeleton/internal/app"
	"skeleton/internal/config"
)

func run() {

}

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		panic(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	app.NewApp(cfg)

}
