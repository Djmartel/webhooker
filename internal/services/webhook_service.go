package services

import (
	"log"
	"net/url"

	"webhooker/m/internal/models"
	"webhooker/m/internal/store"
)

type WebhookService struct {
	store *store.WebhookStore
}

func NewWebhookService(store *store.WebhookStore) *WebhookService {
	return &WebhookService{
		store: store,
	}
}

func (s *WebhookService) RegisterWebhook(req models.WebhookRequest) (*models.Webhook, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	if _, err := url.Parse(req.URL); err != nil {
		return nil, models.ErrInvalidURL
	}

	webhook := s.store.AddWebhook(req.URL)
	log.Printf("Registered webhook: ID=%s, URL=%s", webhook.ID, webhook.URL)

	return &webhook, nil
}

func (s *WebhookService) DeleteWebhook(id string) error {
	if err := s.store.DeleteWebhook(id); err != nil {
		return err
	}

	log.Printf("Deleted webhook: ID=%s", id)
	return nil
}

func (s *WebhookService) GetWebhook(id string) (*models.Webhook, error) {
	webhook, exists := s.store.GetWebhook(id)
	if !exists {
		return nil, models.ErrWebhookNotFound
	}
	return &webhook, nil
}

func (s *WebhookService) ListWebhooks() []models.Webhook {
	return s.store.ListWebhooks()
}
