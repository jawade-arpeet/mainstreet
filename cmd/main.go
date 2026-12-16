package main

import (
	"mainstreet/internal/config"
	"mainstreet/internal/server"
)

func main() {
	if err := config.Load(); err != nil {
		panic(err)
	}

	if err := server.New().Start(); err != nil {
		panic(err)
	}
}
