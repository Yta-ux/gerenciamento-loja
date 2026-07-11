package model

import (
	"time"
	"context"
)


type Client struct {
	ID string `json:"id"`
	Name string `json:"name"`
	Email string `json:"email"`
	PasswordHash string `json:"-"`
	CreatedAt time.Time `json:"created_at"`
	
}

type ClientRepository interface {
	Create(ctx context.Context, client Client) error
	FindByID(ctx context.Context, id string) (Client, error)
	ListClients(ctx context.Context, limit int, offset int) ([]Client, error)
	FindByEmail(ctx context.Context, email string) (Client, error)
	
}