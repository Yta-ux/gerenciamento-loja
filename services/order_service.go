package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/yta-ux/gerenciamento-loja/model"
)

type OrderService struct {
	orderRepo   model.OrderRepository
	clientRepo  model.ClientRepository
	productRepo model.ProductRepository
}

func NewOrderService(
	orderRepo model.OrderRepository,
	clientRepo model.ClientRepository,
	productRepo model.ProductRepository,
) *OrderService {
	return &OrderService{
		orderRepo:   orderRepo,
		clientRepo:  clientRepo,
		productRepo: productRepo,
	}
}

func (s *OrderService) CreateOrder(ctx context.Context, clientID string, items []model.ItemOrder) (model.Order, error) {
	if clientID == "" {
		return model.Order{}, errors.New("client_id is required")
	}
	_, err := s.clientRepo.FindByID(ctx, clientID)
	if err != nil {
		return model.Order{}, model.ErrClientNotFound
	}

	if len(items) == 0 {
		return model.Order{}, model.ErrEmptyOrder
	}

	var orderItems []model.ItemOrder
	var total float64
	const (
		discountThreshold = 5000.0
		discountRate = 0.10
	)

	for _, item := range items {
		if item.Quantity <= 0 {
			return model.Order{}, model.ErrInvalidQuantity
		}

		product, err := s.productRepo.FindByID(ctx, item.ProductID)
		if err != nil {
			return model.Order{}, model.ErrProductNotFound
		}

		if product.Stock < item.Quantity {
			return model.Order{}, model.ErrInsufficientStock
		}

		item.Price = product.Price
		total += item.Price * float64(item.Quantity)

		orderItems = append(orderItems, item)
	}


	if total > discountThreshold {
		total = total - (discountRate * total)
	}

	order := model.Order{
		ClientID:  clientID,
		Status:    model.StatusPending,
		Total:     total,
		Items:     orderItems,
		CreatedAt: time.Now(),
	}

	err = s.orderRepo.Create(ctx, &order)
	if err != nil {
		return model.Order{}, fmt.Errorf("failed to save order: %w", err)
	}

	return order, nil
}

func (s *OrderService) PayOrder(ctx context.Context, orderID string) error {
	order, err := s.orderRepo.FindByID(ctx, orderID)
	if err != nil {
		return err
	}

	if order.Status != model.StatusPending {
		return model.ErrInvalidStatusTransition
	}

	return s.orderRepo.UpdateStatus(ctx, orderID, model.StatusPaid)
}

func (s *OrderService) CancelOrder(ctx context.Context, orderID string) error {
	order, err := s.orderRepo.FindByID(ctx, orderID)
	if err != nil {
		return err
	}

	if order.Status != model.StatusPending {
		return model.ErrInvalidStatusTransition
	}

	return s.orderRepo.UpdateStatus(ctx, orderID, model.StatusCanceled)
}

func (s *OrderService) GetByID(ctx context.Context, id string) (model.Order, error) {
	if id == "" {
		return model.Order{}, errors.New("order id is required")
	}
	return s.orderRepo.FindByID(ctx, id)
}

func (s *OrderService) List(ctx context.Context, limit, offset int) ([]model.Order, error) {
	if limit <= 0 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}
	return s.orderRepo.ListOrders(ctx, limit, offset)
}

func (s *OrderService) Filter(ctx context.Context, limit int, offset int, predicate func(model.Order) bool) ([]model.Order, error){
	orders, err := s.List(ctx, limit, offset)

	if err != nil {
        return nil, err
    }

	var filtered []model.Order

	for _, order := range orders{
		if predicate(order){
		filtered = append(filtered, order)
		}
	}

	return filtered, nil
}