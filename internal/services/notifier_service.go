package services

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"webhooker/m/internal/config"
	"webhooker/m/internal/models"
	"webhooker/m/internal/store"
)

type NotifierService struct {
	client *http.Client
	config *config.Config
	store  *store.WebhookStore
}

func NewNotifierService(config *config.Config, store *store.WebhookStore) *NotifierService {
	return &NotifierService{
		client: &http.Client{
			Timeout: config.WebhookTimeout,
		},
		config: config,
		store:  store,
	}
}
func (s *NotifierService) NotifyWebhooks(order *models.Order) {
	webhooks := s.store.ListWebhooks()

	if len(webhooks) == 0 {
		log.Println("No webhooks registered to notify")
		return
	}

	log.Printf("Notifying %d webhooks for order %s", len(webhooks), order.ID)

	event := models.WebhookEvent{
		EventType: "order.created",
		Timestamp: time.Now(),
		Data:      *order,
	}

	eventJSON, err := json.Marshal(event)
	if err != nil {
		log.Printf("Error marshaling webhook event: %v", err)
		return
	}

	var wg sync.WaitGroup
	sem := make(chan struct{}, s.config.MaxConcurrentWebhooks)

	for _, webhook := range webhooks {
		wg.Add(1)
		sem <- struct{}{}

		go func(w models.Webhook) {
			defer wg.Done()
			defer func() { <-sem }()

			ctx, cancel := context.WithTimeout(context.Background(), s.config.WebhookTimeout)
			defer cancel()

			s.sendWebhook(ctx, w, eventJSON)
		}(webhook)
	}

	wg.Wait()
	log.Printf("Finished notifying %d webhooks for order %s", len(webhooks), order.ID)
}

func (s *NotifierService) sendWebhook(ctx context.Context, webhook models.Webhook, payload []byte) {
	start := time.Now()

	req, err := http.NewRequestWithContext(ctx, "POST", webhook.URL, bytes.NewBuffer(payload))
	if err != nil {
		log.Printf("Error creating request for webhook %s: %v", webhook.ID, err)
		return
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Webhook-Event", "order.created")
	req.Header.Set("X-Webhook-ID", webhook.ID)

	resp, err := s.client.Do(req)
	duration := time.Since(start)

	if err != nil {
		log.Printf("Error sending webhook to %s (ID: %s) after %v: %v",
			webhook.URL, webhook.ID, duration, err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		log.Printf("Successfully sent webhook to %s (ID: %s) - Status: %d, Duration: %v",
			webhook.URL, webhook.ID, resp.StatusCode, duration)
	} else {
		log.Printf("Webhook %s (ID: %s) returned non-2xx status: %d, Duration: %v",
			webhook.URL, webhook.ID, resp.StatusCode, duration)
	}
}
