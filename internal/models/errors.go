package models

import "errors"

var (
	ErrCustomerNameRequired = errors.New("Customer name is required")
	ErrInvalidAmount        = errors.New("Total amount must be greater than 0")
	ErrURLRequired          = errors.New("URL is required")
	ErrInvalidURL           = errors.New("Invalid URL format")
	ErrWebhookNotFound      = errors.New("Webhook not found")
)
