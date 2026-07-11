package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/yta-ux/gerenciamento-loja/model"
	"golang.org/x/crypto/bcrypt"
)

type ClientService struct {
	clientRepo model.ClientRepository
}

func NewClientService(repo model.ClientRepository) *ClientService {
	return &ClientService{clientRepo: repo}
}

func (s *ClientService) CreateClient(ctx context.Context, name, email, password string) (model.Client, error) {
	if name == "" || email == "" || password == "" {
		return model.Client{}, fmt.Errorf("fields required")
	}

	existingClient, err := s.clientRepo.FindByEmail(ctx, email)

	if err == nil && existingClient.Email == email {
		return model.Client{}, model.ErrEmailAlreadyExists
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	if err != nil {
		return model.Client{}, fmt.Errorf("failed to generate password hash: %w", err)
	}

	client := model.Client{
		Name: name,
		Email: email,
		PasswordHash: string(hashedPassword),
		CreatedAt: time.Now(),
	}

	err = s.clientRepo.Create(ctx, client)
	if err != nil {
		return model.Client{}, fmt.Errorf("failed to persist client: %w", err)
	}

	return s.clientRepo.FindByEmail(ctx, email)
}

func (s *ClientService) GetByID(ctx context.Context, id string) (model.Client, error){
	if id == ""{
		return model.Client{}, errors.New("client id is required")
	}
	return s.clientRepo.FindByID(ctx, id)
}

func (s *ClientService) GetByEmail(ctx context.Context, email string) (model.Client, error){
	if email == ""{
		return model.Client{}, errors.New("client email is required")
	}
	return s.clientRepo.FindByEmail(ctx, email)
}

func (s *ClientService) List(ctx context.Context, limit int, offset int) ([]model.Client, error){
	if limit <=0{
		limit = 10
	}
	if offset <=0 {
		offset = 0
	}

	return s.clientRepo.ListClients(ctx, limit, offset)
}