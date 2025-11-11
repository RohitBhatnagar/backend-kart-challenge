package order

import (
	"context"
	"fmt"

	"github.com/backend-kart-challenge/internal/coupon"
	orderErr "github.com/backend-kart-challenge/internal/order"
	"github.com/backend-kart-challenge/internal/order/model"
	order "github.com/backend-kart-challenge/internal/order/repository"
	product "github.com/backend-kart-challenge/internal/product/repository"
	"github.com/google/uuid"
)

type Service interface {
	Place(ctx context.Context, o *model.Order) error
}

type service struct {
	repo        order.Repository
	productRepo product.Repository
	cv          coupon.CouponValidator
}

func NewService(repo order.Repository, prodRepo product.Repository, cv coupon.CouponValidator) Service {
	return &service{repo: repo, productRepo: prodRepo, cv: cv}
}

func (s *service) Place(ctx context.Context, o *model.Order) error {
	o.ID = uuid.NewString()

	if o.CouponCode != "" {
		valid, err := s.cv.ValidateCoupon(o.CouponCode)
		if err != nil {
			return orderErr.ErrFailedToValidateCoupon
		}

		if !valid {
			return orderErr.ErrInValidCoupon
		}
	}

	for _, item := range o.Items {
		_, err := s.productRepo.FindByID(ctx, fmt.Sprintf("%v", item.ProductID))
		if err != nil {
			return fmt.Errorf("product not found: %v", item.ProductID)
		}
	}
	return s.repo.Create(ctx, o)
}
