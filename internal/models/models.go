package models

import (
	"time"
)

type Order struct {
	ID           string    `json:"id"`
	CustomerName string    `json:"customer_name"`
	TotalAmount  float64   `json:"total_amount"`
	CreatedAt    time.Time `json:"created_at"`
}

type OrderRequest struct {
	CustomerName string  `json:"customer_name"`
	TotalAmount  float64 `json:"total_amount"`
}

func (r *OrderRequest) Validate() error {
	if r.CustomerName == "" {
		return ErrCustomerNameRequired
	}
	if r.TotalAmount <= 0 {
		return ErrInvalidAmount
	}
	return nil
}

type Webhook struct {
	ID        string    `json:"id"`
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
}

type WebhookRequest struct {
	URL string `json:"url"`
}

func (r *WebhookRequest) Validate() error {
	if r.URL == "" {
		return ErrURLRequired
	}
	return nil
}

type WebhookEvent struct {
	EventType string    `json:"event_type"`
	Timestamp time.Time `json:"timestamp"`
	Data      Order     `json:"data"`
}

type WebhookListResponse struct {
	Webhooks []Webhook `json:"webhooks"`
	Count    int       `json:"count"`
}

type HealthResponse struct {
	Status string `json:"status"`
	Time   string `json:"time"`
}
