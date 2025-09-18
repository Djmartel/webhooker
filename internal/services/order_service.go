package services

import (
	"log"
	"time"
	"webhooker/m/internal/models"

	"github.com/google/uuid"
)

type OrderService struct {
	notifier *NotifierService
}

func NewOrderService(notifier *NotifierService) *OrderService {
	return &OrderService{
		notifier: notifier,
	}
}

func (s *OrderService) CreateOrder(req models.OrderRequest) (*models.Order, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	order := &models.Order{
		ID:           uuid.New().String(),
		CustomerName: req.CustomerName,
		TotalAmount:  req.TotalAmount,
		CreatedAt:    time.Now(),
	}

	log.Printf("Created order: ID=%s, Customer=%s, Amount=%.2f",
		order.ID, order.CustomerName, order.TotalAmount)

	go s.notifier.NotifyWebhooks(order)

	return order, nil
}
