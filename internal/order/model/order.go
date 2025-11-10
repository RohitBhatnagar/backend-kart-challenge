package model

import (
	"time"
)

type Order struct {
	ID         string      `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	CouponCode string      `gorm:"type:varchar(16)" json:"coupon_code,omitempty"`
	CreatedAt  time.Time   `gorm:"autoCreateTime" json:"created_at"`
	Items      []OrderItem `gorm:"foreignKey:OrderID;constraint:OnDelete:CASCADE" json:"items" validate:"required,dive"`
}

type OrderItem struct {
	ID        uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	OrderID   string `gorm:"type:uuid;not null;index" json:"order_id,omitempty"`
	ProductID int    `gorm:"not null" json:"product_id" validate:"required"`
	Quantity  int    `gorm:"not null" json:"quantity" validate:"required,gt=0"`
}
