package model

import (
	"context"
	"time"
)

type OrderStatus string 

const (
	StatusPending   OrderStatus = "PENDING"
    StatusPaid      OrderStatus = "PAID"
    StatusCanceled  OrderStatus = "CANCELED"
) 

type Order struct {
	ID string `json:"id"`
	ClientID string `json:"client_id"`
	Status OrderStatus `json:"status"`
	Total float64 `json:"total"`
	Items []ItemOrder `json:"items"`
	CreatedAt time.Time `json:"created_at"`
	
}

type OrderRepository interface {
	Create(ctx context.Context, order *Order) error
	FindByID(ctx context.Context, id string) (Order, error)
	UpdateStatus(ctx context.Context, id string, status OrderStatus) error 
	ListOrders(ctx context.Context, limit int, offset int) ([]Order, error)	
}