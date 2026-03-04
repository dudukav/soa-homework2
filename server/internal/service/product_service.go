package service

import (
	"context"
	"errors"

	openapi "github.com/GIT_USER_ID/GIT_REPO_ID/go"
	"github.com/GIT_USER_ID/GIT_REPO_ID/internal/repository"
	"github.com/google/uuid"
)

type ProductService struct {
	repo *repository.ProductRepo
}

func NewProductService(repo *repository.ProductRepo) *ProductService {
	return &ProductService{repo: repo}
}

func (s *ProductService) CreateProduct(ctx context.Context, p *openapi.ProductCreate) (*openapi.ProductResponse, error) {
	return s.repo.CreateProduct(ctx, p)
}

func (s *ProductService) GetProductByID(ctx context.Context, id string) (*openapi.ProductResponse, error) {
	prodID, err := uuid.Parse(id)
	if err != nil {
		return nil, errors.New("INVALID_PRODUCT_ID")
	}
	return s.repo.GetProductByID(ctx, prodID)
}

func (s *ProductService) GetProducts(ctx context.Context, limit, offset int) ([]*openapi.ProductResponse, error) {
	return s.repo.GetProduсts(limit, offset)
}

func (s *ProductService) UpdateProduct(ctx context.Context, p *openapi.ProductUpdate) error {
	return s.repo.Update(ctx, p)
}

func (s *ProductService) DeleteProduct(ctx context.Context, id string) error {
	prodID, err := uuid.Parse(id)
	if err != nil {
		return errors.New("INVALID_PRODUCT_ID")
	}
	return s.repo.Delete(ctx, prodID)
}

func (s *ProductService) AdjustStock(ctx context.Context, productID string, delta int) error {
	return s.repo.AdjustStock(ctx, productID, delta)
}