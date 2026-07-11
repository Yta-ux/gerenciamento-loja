package model

import (
	"time"
	"context"
)


type Product struct {
	ID string `json:"id"`
	Name string `json:"name"`
	Price float64 `json:"price"`
	Stock int `json:"stock"`
	CreatedAt time.Time `json:"created_at"`
	
}

type ProductRepository interface {
	Create(ctx context.Context, product *Product) error
	FindByID(ctx context.Context, id string) (Product, error)
	ListProducts(ctx context.Context, limit int, offset int) ([]Product, error)
}