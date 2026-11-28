package order

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	maxQty   = 1_000_000
	maxTotal = 2_147_483_647
)

var ErrNotFound = errors.New("order not found")

type ValidationError struct{ Msg string }

func (e *ValidationError) Error() string { return e.Msg }

type InsufficientStockError struct {
	SKU       string
	Available int
	Requested int
}

func (e *InsufficientStockError) Error() string {
	return fmt.Sprintf("insufficient stock for %s: available %d, requested %d", e.SKU, e.Available, e.Requested)
}

type Item struct {
	SKU       string `json:"sku"`
	Name      string `json:"name"`
	Qty       int    `json:"qty"`
	UnitPrice int    `json:"unit_price"`
}

type Order struct {
	ID          int        `json:"id"`
	Customer    string     `json:"customer"`
	Status      string     `json:"status"`
	Total       int        `json:"total"`
	CreatedAt   time.Time  `json:"created_at"`
	CancelledAt *time.Time `json:"cancelled_at"`
	Items       []Item     `json:"items"`
}

type ItemInput struct {
	SKU       string `json:"sku"`
	Qty       int    `json:"qty"`
	Price     *int   `json:"price"`
	UnitPrice *int   `json:"unit_price"`
}

type CreateInput struct {
	Customer string      `json:"customer"`
	Items    []ItemInput `json:"items"`
}

func (in *CreateInput) Validate() string {
	in.Customer = strings.TrimSpace(in.Customer)
	if in.Customer == "" {
		return "customer is required"
	}
	if len(in.Items) == 0 {
		return "items must not be empty"
	}

	seen := make(map[string]bool, len(in.Items))
	for i := range in.Items {
		it := &in.Items[i]
		it.SKU = strings.TrimSpace(it.SKU)
		switch {
		case it.SKU == "":
			return fmt.Sprintf("items[%d]: sku is required", i)
		case it.Price != nil || it.UnitPrice != nil:
			return fmt.Sprintf("items[%d]: price must not be sent; it is taken from the server", i)
		case it.Qty < 1:
			return fmt.Sprintf("items[%d]: qty must be an integer > 0", i)
		case it.Qty > maxQty:
			return fmt.Sprintf("items[%d]: qty must be <= %d", i, maxQty)
		case seen[it.SKU]:
			return fmt.Sprintf("duplicate sku in order: %s", it.SKU)
		}
		seen[it.SKU] = true
	}
	return ""
}