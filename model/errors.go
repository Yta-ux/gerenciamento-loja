package model

import "errors"

var (
	ErrClientNotFound          = errors.New("client not found")
	ErrProductNotFound         = errors.New("product not found")
	ErrOrderNotFound           = errors.New("order not found")
	ErrEmailAlreadyExists      = errors.New("email already registered")
	ErrInsufficientStock       = errors.New("insufficient stock")
	ErrInvalidQuantity         = errors.New("quantity must be greater than zero")
	ErrEmptyOrder              = errors.New("order must have at least one item")
	ErrInvalidStatusTransition = errors.New("invalid order status transition")
)
