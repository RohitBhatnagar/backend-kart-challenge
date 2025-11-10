package order

import (
	"context"

	"github.com/backend-kart-challenge/internal/order/model"
	"gorm.io/gorm"
)

type Repository interface {
	Create(ctx context.Context, order *model.Order) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) Create(ctx context.Context, order *model.Order) error {
	return r.db.WithContext(ctx).Create(order).Error
}
