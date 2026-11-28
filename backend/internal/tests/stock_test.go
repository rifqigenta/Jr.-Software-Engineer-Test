package tests

import (
	"errors"
	"testing"

	"stockflow/backend/internal/product"
)

func intPtr(n int) *int { return &n }

func TestAdjustStock_HappyPath(t *testing.T) {
	reset(t)
	id := seedProduct(t, "TST001", 10000, 5)
	repo := product.NewRepo(pool)

	p, err := repo.AdjustStock(ctx, id, product.StockInput{Type: "in", Qty: intPtr(10)})
	if err != nil {
		t.Fatalf("stock in: %v", err)
	}
	if p.Stock != 15 {
		t.Fatalf("after IN 10: stock = %d, want 15", p.Stock)
	}

	p, err = repo.AdjustStock(ctx, id, product.StockInput{Type: "out", Qty: intPtr(4)})
	if err != nil {
		t.Fatalf("stock out: %v", err)
	}
	if p.Stock != 11 {
		t.Fatalf("after OUT 4: stock = %d, want 11", p.Stock)
	}
	if p.LastMovementAt == nil {
		t.Error("last_movement_at should be set after an adjustment")
	}
	if got := stockOf(t, id); got != 11 {
		t.Fatalf("stock in database = %d, want 11", got)
	}

	movements, err := repo.Movements(ctx, id)
	if err != nil {
		t.Fatalf("movements: %v", err)
	}
	if len(movements) != 2 {
		t.Fatalf("movements = %d, want 2", len(movements))
	}
	if movements[0].Type != "out" || movements[0].Qty != 4 {
		t.Errorf("latest movement = %s %d, want out 4", movements[0].Type, movements[0].Qty)
	}
	if movements[1].Type != "in" || movements[1].Qty != 10 {
		t.Errorf("older movement = %s %d, want in 10", movements[1].Type, movements[1].Qty)
	}
}

func TestAdjustStock_InsufficientStock_NoChange(t *testing.T) {
	reset(t)
	id := seedProduct(t, "TST002", 10000, 3)
	repo := product.NewRepo(pool)

	_, err := repo.AdjustStock(ctx, id, product.StockInput{Type: "out", Qty: intPtr(5)})

	var ise *product.InsufficientStockError
	if !errors.As(err, &ise) {
		t.Fatalf("error = %v, want InsufficientStockError", err)
	}
	if ise.SKU != "TST002" || ise.Available != 3 {
		t.Errorf("error details = sku %q available %d, want TST002 and 3", ise.SKU, ise.Available)
	}
	if got := stockOf(t, id); got != 3 {
		t.Errorf("stock after rejected OUT = %d, want 3 (unchanged)", got)
	}
	if n := movementCount(t, id); n != 0 {
		t.Errorf("movements after rejected OUT = %d, want 0", n)
	}
}

func TestAdjustStock_ProductNotFound(t *testing.T) {
	reset(t)
	repo := product.NewRepo(pool)

	_, err := repo.AdjustStock(ctx, 999, product.StockInput{Type: "in", Qty: intPtr(1)})
	if !errors.Is(err, product.ErrNotFound) {
		t.Fatalf("error = %v, want ErrNotFound", err)
	}
}