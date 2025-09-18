package api

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"webhooker/m/internal/config"
	"webhooker/m/internal/handlers"
	"webhooker/m/internal/services"
	"webhooker/m/internal/store"
)

type Server struct {
	mux    *http.ServeMux
	config *config.Config
}

func NewServer(cfg *config.Config) *Server {
	s := &Server{
		mux:    http.NewServeMux(),
		config: cfg,
	}

	s.setupRoutes()
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	// Middleware to log each request
	defer func() {
		log.Printf("%s %s %v", r.Method, r.URL.Path, time.Since(start))
	}()

	// Middleware to recover from panics
	defer func() {
		if err := recover(); err != nil {
			log.Printf("Panic recovered: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}
	}()

	s.mux.ServeHTTP(w, r)
}

func (s *Server) setupRoutes() {
	webhookStore := store.NewWebhookStore()

	notifierService := services.NewNotifierService(s.config, webhookStore)
	webhookService := services.NewWebhookService(webhookStore)
	orderService := services.NewOrderService(notifierService)

	orderHandler := handlers.NewOrderHandler(orderService)
	webhookHandler := handlers.NewWebhookHandler(webhookService)

	s.mux.HandleFunc("POST /orders", orderHandler.CreateOrder)
	s.mux.HandleFunc("POST /webhooks", webhookHandler.RegisterWebhook)
	s.mux.HandleFunc("GET /webhooks", webhookHandler.ListWebhooks)
	s.mux.HandleFunc("DELETE /webhooks/{id}", webhookHandler.DeleteWebhook)

	s.mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "ok")
	})
}
