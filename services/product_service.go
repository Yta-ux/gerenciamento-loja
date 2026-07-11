package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/yta-ux/gerenciamento-loja/model"
)

type ProductService struct {
	productRepo model.ProductRepository
}

func NewProductService(repo model.ProductRepository) *ProductService {
	return &ProductService{productRepo: repo}
}

func (s *ProductService) Create(ctx context.Context, name string, price float64, stock int ) (model.Product, error){
	
	var errs []error
	
	if name == ""  {
		errs = append(errs, errors.New("product name cannot be empty"))
	}
	
	if price <= 0   {
		errs = append(errs, errors.New("product price must be greater than zero"))
	}

	if stock < 0   {
		errs = append(errs, errors.New("product stock cannot be negative"))
	}

	if len(errs) > 0 {
		return model.Product{}, errors.Join(errs...)
	}

	product := model.Product{
		Name: name,
		Price: price,
		Stock: stock,
	}

	err := s.productRepo.Create(ctx, &product)

	if err != nil {
		return model.Product{}, fmt.Errorf("failed to create product: %w", err)
	}

	return product, nil
}

func (s *ProductService) GetByID(ctx context.Context, id string) (model.Product, error){
	if id == ""{
		return model.Product{}, errors.New("invalid product id")
	}

	return s.productRepo.FindByID(ctx, id)
}

func (s *ProductService) List(ctx context.Context, limit int, offset int) ([]model.Product, error){
	if limit <=0{
		limit = 10
	}
	if offset <= 0{
		offset = 0
	}

	return s.productRepo.ListProducts(ctx, limit, offset)
}