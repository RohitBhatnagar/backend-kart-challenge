package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

type Image struct {
	Thumbnail string `json:"thumbnail" validate:"required,url"`
	Mobile    string `json:"mobile"    validate:"required,url"`
	Tablet    string `json:"tablet"    validate:"required,url"`
	Desktop   string `json:"desktop"   validate:"required,url"`
}

// Implement the sql.Scanner interface
func (i *Image) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("Image.Scan: expected []byte, got %T", value)
	}
	return json.Unmarshal(bytes, i)
}

// Implement the driver.Valuer interface
func (i Image) Value() (driver.Value, error) {
	return json.Marshal(i)
}

type Product struct {
	ID        int       `gorm:"primaryKey;autoIncrement" json:"id"`
	Name      string    `gorm:"type:text;not null" json:"name" validate:"required"`
	Price     float64   `gorm:"type:numeric;not null" json:"price" validate:"required,gt=0"`
	Category  string    `gorm:"type:text" json:"category,omitempty"`
	CreatedAt time.Time `gorm:"not null;default:now()" json:"created_at"`
	Image     Image     `gorm:"type:jsonb;not null" json:"image" validate:"required"`
}
