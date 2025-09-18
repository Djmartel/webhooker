package handlers

import (
	"encoding/json"
	"net/http"

	"webhooker/m/internal/models"
	"webhooker/m/internal/services"
)

type OrderHandler struct {
	service *services.OrderService
}

func NewOrderHandler(service *services.OrderService) *OrderHandler {
	return &OrderHandler{
		service: service,
	}
}

func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	var req models.OrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	order, err := h.service.CreateOrder(req)
	if err != nil {
		switch err {
		case models.ErrCustomerNameRequired:
			respondWithError(w, http.StatusBadRequest, "Customer name is required")
		case models.ErrInvalidAmount:
			respondWithError(w, http.StatusBadRequest, "Total amount must be greater than 0")
		default:
			respondWithError(w, http.StatusInternalServerError, "Failed to create order")
		}
		return
	}

	respondWithJSON(w, http.StatusCreated, order)
}
