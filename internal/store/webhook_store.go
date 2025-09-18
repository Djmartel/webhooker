package store

import (
	"sync"
	"time"
	"webhooker/m/internal/models"

	"github.com/google/uuid"
)

type WebhookStore struct {
	mu       sync.RWMutex
	webhooks map[string]models.Webhook
}

func NewWebhookStore() *WebhookStore {
	return &WebhookStore{
		webhooks: make(map[string]models.Webhook),
	}
}

func (ws *WebhookStore) AddWebhook(url string) models.Webhook {
	ws.mu.Lock()
	defer ws.mu.Unlock()

	webhook := models.Webhook{
		ID:        uuid.New().String(),
		URL:       url,
		CreatedAt: time.Now(),
	}

	ws.webhooks[webhook.ID] = webhook
	return webhook
}

func (ws *WebhookStore) GetWebhook(id string) (models.Webhook, bool) {
	ws.mu.RLock()
	defer ws.mu.RUnlock()

	webhook, exists := ws.webhooks[id]
	return webhook, exists
}

func (ws *WebhookStore) DeleteWebhook(id string) error {
	ws.mu.Lock()
	defer ws.mu.Unlock()

	if _, exists := ws.webhooks[id]; !exists {
		return models.ErrWebhookNotFound
	}

	delete(ws.webhooks, id)
	return nil
}

func (ws *WebhookStore) ListWebhooks() []models.Webhook {
	ws.mu.RLock()
	defer ws.mu.RUnlock()

	webhooks := make([]models.Webhook, 0, len(ws.webhooks))
	for _, webhook := range ws.webhooks {
		webhooks = append(webhooks, webhook)
	}

	return webhooks
}

func (ws *WebhookStore) CountWebhooks() int {
	ws.mu.RLock()
	defer ws.mu.RUnlock()

	return len(ws.webhooks)
}
