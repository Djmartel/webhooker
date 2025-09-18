package handlers

import (
	"encoding/json"
	"net/http"

	"webhooker/m/internal/models"
	"webhooker/m/internal/services"
)

type WebhookHandler struct {
	service *services.WebhookService
}

func NewWebhookHandler(service *services.WebhookService) *WebhookHandler {
	return &WebhookHandler{
		service: service,
	}
}

func (h *WebhookHandler) RegisterWebhook(w http.ResponseWriter, r *http.Request) {
	var req models.WebhookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	webhook, err := h.service.RegisterWebhook(req)
	if err != nil {
		switch err {
		case models.ErrURLRequired:
			respondWithError(w, http.StatusBadRequest, "URL is required")
		case models.ErrInvalidURL:
			respondWithError(w, http.StatusBadRequest, "Invalid URL format")
		default:
			respondWithError(w, http.StatusInternalServerError, "Failed to register webhook")
		}
		return
	}

	respondWithJSON(w, http.StatusCreated, webhook)
}

func (h *WebhookHandler) DeleteWebhook(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if err := h.service.DeleteWebhook(id); err != nil {
		if err == models.ErrWebhookNotFound {
			respondWithError(w, http.StatusNotFound, "Webhook not found")
		} else {
			respondWithError(w, http.StatusInternalServerError, "Failed to delete webhook")
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *WebhookHandler) ListWebhooks(w http.ResponseWriter, r *http.Request) {
	webhooks := h.service.ListWebhooks()

	response := models.WebhookListResponse{
		Webhooks: webhooks,
		Count:    len(webhooks),
	}

	respondWithJSON(w, http.StatusOK, response)
}
