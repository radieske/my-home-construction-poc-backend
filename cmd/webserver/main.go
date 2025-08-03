package main

import (
	"log"

	server "github.com/radieske/my-home-construction-poc-backend/internal/infra/web/http"
)

func main() {
	if err := server.Start(); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
