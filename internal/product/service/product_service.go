package product

import (
	"context"

	"github.com/backend-kart-challenge/internal/product/model"
	product "github.com/backend-kart-challenge/internal/product/repository"
)

type Service interface {
	List(ctx context.Context) ([]model.Product, error)
	Get(ctx context.Context, id string) (*model.Product, error)
}

type service struct {
	repo product.Repository
}

func NewService(r product.Repository) Service { return &service{repo: r} }

func (s *service) List(ctx context.Context) ([]model.Product, error) {
	return s.repo.FindAll(ctx)
}

func (s *service) Get(ctx context.Context, id string) (*model.Product, error) {
	return s.repo.FindByID(ctx, id)
}
