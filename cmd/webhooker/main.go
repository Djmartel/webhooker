package main

import (
	"log"
	"net/http"

	"webhooker/m/internal/api"
	"webhooker/m/internal/config"
)

func main() {
	cfg := config.New()

	server := api.NewServer(cfg)

	log.Printf("Starting webhook service on %s", cfg.ServerAddress)
	log.Println("Endpoints:")
	log.Println("  POST   /orders        - Create a new order")
	log.Println("  POST   /webhooks      - Register a webhook")
	log.Println("  DELETE /webhooks/{id} - Remove a webhook")
	log.Println("  GET    /webhooks      - List all webhooks")
	log.Println("  GET    /healthz       - Health check")

	if err := http.ListenAndServe(cfg.ServerAddress, server); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
