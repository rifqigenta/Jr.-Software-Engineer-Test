package tests

import (
	"testing"

	"stockflow/backend/internal/product"
)

func TestListProducts_StatusFilter(t *testing.T) {
	reset(t)
	seedProduct(t, "L1", 1000, 50)
	seedProduct(t, "L2", 1000, 10)
	seedProduct(t, "L3", 1000, 11)
	seedProduct(t, "L4", 1000, 3)
	if _, err := pool.Exec(ctx, `UPDATE products SET is_active = FALSE WHERE sku = 'L4'`); err != nil {
		t.Fatalf("deactivate: %v", err)
	}
	repo := product.NewRepo(pool)

	want := map[string]int{"": 4, "all": 4, "active": 3, "inactive": 1, "low": 2}
	for status, total := range want {
		t.Run("status="+status, func(t *testing.T) {
			_, got, err := repo.List(ctx, "", status, 1, 10)
			if err != nil {
				t.Fatalf("list: %v", err)
			}
			if got != total {
				t.Errorf("total = %d, want %d", got, total)
			}
		})
	}
}