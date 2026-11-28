package product

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrNotFound   = errors.New("product not found")
	ErrSKUExists  = errors.New("sku already exists")
	ErrSKUInUse   = errors.New("sku is used by existing orders")
	ErrHasHistory = errors.New("product has stock history")
)

type Product struct {
	ID             int        `json:"id"`
	SKU            string     `json:"sku"`
	Name           string     `json:"name"`
	Price          int        `json:"price"`
	Stock          int        `json:"stock"`
	IsActive       bool       `json:"is_active"`
	CreatedAt      time.Time  `json:"created_at"`
	LastMovementAt *time.Time `json:"last_movement_at"`
}

type ListResponse struct {
	Data  []Product `json:"data"`
	Page  int       `json:"page"`
	Limit int       `json:"limit"`
	Total int       `json:"total"`
}

type Input struct {
	SKU      string `json:"sku"`
	Name     string `json:"name"`
	Price    *int   `json:"price"`
	IsActive *bool  `json:"is_active"`
}

func (in *Input) Validate() string {
	in.SKU = strings.TrimSpace(in.SKU)
	in.Name = strings.TrimSpace(in.Name)
	switch {
	case in.SKU == "":
		return "sku is required"
	case in.Name == "":
		return "name is required"
	case in.Price == nil:
		return "price is required"
	case *in.Price < 0:
		return "price must be >= 0"
	}
	return ""
}