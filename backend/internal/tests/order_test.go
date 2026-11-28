package tests

import (
	"errors"
	"fmt"
	"sync"
	"testing"

	"stockflow/backend/internal/order"
	"stockflow/backend/internal/product"
)

func item(sku string, qty int) order.ItemInput {
	return order.ItemInput{SKU: sku, Qty: qty}
}

func countRows(t *testing.T, table string) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(ctx, fmt.Sprintf("SELECT COUNT(*) FROM %s", table)).Scan(&n); err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	return n
}

func TestCreateInput_Validate(t *testing.T) {
	price := 1
	cases := []struct {
		name    string
		in      order.CreateInput
		wantErr bool
	}{
		{"valid", order.CreateInput{Customer: "A", Items: []order.ItemInput{item("X", 1)}}, false},
		{"empty customer", order.CreateInput{Customer: " ", Items: []order.ItemInput{item("X", 1)}}, true},
		{"empty items", order.CreateInput{Customer: "A"}, true},
		{"qty zero", order.CreateInput{Customer: "A", Items: []order.ItemInput{item("X", 0)}}, true},
		{"qty negative", order.CreateInput{Customer: "A", Items: []order.ItemInput{item("X", -2)}}, true},
		{"duplicate sku", order.CreateInput{Customer: "A", Items: []order.ItemInput{item("X", 1), item("X", 2)}}, true},
		{"client sends price", order.CreateInput{Customer: "A", Items: []order.ItemInput{{SKU: "X", Qty: 1, Price: &price}}}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			msg := tc.in.Validate()
			if (msg != "") != tc.wantErr {
				t.Fatalf("Validate() = %q, wantErr = %v", msg, tc.wantErr)
			}
		})
	}
}

func TestCreateOrder_HappyPath(t *testing.T) {
	reset(t)
	idA := seedProduct(t, "TSTA", 10000, 10)
	idB := seedProduct(t, "TSTB", 2500, 5)
	orders := order.NewRepo(pool)
	products := product.NewRepo(pool)

	orderID, err := orders.Create(ctx, order.CreateInput{
		Customer: "Andi",
		Items:    []order.ItemInput{item("TSTA", 3), item("TSTB", 2)},
	})
	if err != nil {
		t.Fatalf("create order: %v", err)
	}

	o, err := orders.Get(ctx, orderID)
	if err != nil {
		t.Fatalf("get order: %v", err)
	}
	if o.Status != "CREATED" || o.Total != 35000 || len(o.Items) != 2 {
		t.Fatalf("order = status %s total %d items %d, want CREATED 35000 2", o.Status, o.Total, len(o.Items))
	}
	if o.Items[0].UnitPrice != 10000 || o.Items[1].UnitPrice != 2500 {
		t.Errorf("unit prices = %d, %d, want 10000, 2500 (from server)", o.Items[0].UnitPrice, o.Items[1].UnitPrice)
	}

	if got := stockOf(t, idA); got != 7 {
		t.Errorf("stock A = %d, want 7", got)
	}
	if got := stockOf(t, idB); got != 3 {
		t.Errorf("stock B = %d, want 3", got)
	}

	ms, err := products.Movements(ctx, idA)
	if err != nil {
		t.Fatalf("movements: %v", err)
	}
	if len(ms) != 1 || ms[0].Type != "out" || ms[0].Qty != 3 {
		t.Fatalf("movements A = %+v, want one out of 3", ms)
	}
	if ms[0].Note == nil || *ms[0].Note != fmt.Sprintf("Order #%d", orderID) {
		t.Errorf("movement note = %v, want %q", ms[0].Note, fmt.Sprintf("Order #%d", orderID))
	}
}

func TestCreateOrder_InsufficientStock_NoDataChanged(t *testing.T) {
	reset(t)
	idA := seedProduct(t, "TSTA", 10000, 10)
	idB := seedProduct(t, "TSTB", 2500, 1)

	_, err := order.NewRepo(pool).Create(ctx, order.CreateInput{
		Customer: "Andi",
		Items:    []order.ItemInput{item("TSTA", 2), item("TSTB", 5)},
	})

	var ise *order.InsufficientStockError
	if !errors.As(err, &ise) {
		t.Fatalf("error = %v, want InsufficientStockError", err)
	}
	if ise.SKU != "TSTB" || ise.Available != 1 || ise.Requested != 5 {
		t.Errorf("error = sku %q available %d requested %d, want TSTB 1 5", ise.SKU, ise.Available, ise.Requested)
	}

	if got := stockOf(t, idA); got != 10 {
		t.Errorf("stock A = %d, want 10 (unchanged)", got)
	}
	if got := stockOf(t, idB); got != 1 {
		t.Errorf("stock B = %d, want 1 (unchanged)", got)
	}
	if n := movementCount(t, idA) + movementCount(t, idB); n != 0 {
		t.Errorf("movements = %d, want 0", n)
	}
	if n := countRows(t, "sales_orders") + countRows(t, "sales_order_items"); n != 0 {
		t.Errorf("order rows = %d, want 0", n)
	}
}

func TestCreateOrder_RejectsUnknownAndInactiveSKU(t *testing.T) {
	reset(t)
	idA := seedProduct(t, "TSTA", 10000, 10)
	seedProduct(t, "TSTOFF", 5000, 10)
	if _, err := pool.Exec(ctx, `UPDATE products SET is_active = FALSE WHERE sku = 'TSTOFF'`); err != nil {
		t.Fatalf("deactivate: %v", err)
	}
	orders := order.NewRepo(pool)

	cases := []struct {
		name  string
		items []order.ItemInput
	}{
		{"unknown sku", []order.ItemInput{item("TSTA", 1), item("NOPE", 1)}},
		{"inactive product", []order.ItemInput{item("TSTA", 1), item("TSTOFF", 1)}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := orders.Create(ctx, order.CreateInput{Customer: "Andi", Items: tc.items})
			var ve *order.ValidationError
			if !errors.As(err, &ve) {
				t.Fatalf("error = %v, want ValidationError", err)
			}
			if got := stockOf(t, idA); got != 10 {
				t.Errorf("stock A = %d, want 10 (unchanged)", got)
			}
		})
	}
	if n := countRows(t, "sales_orders"); n != 0 {
		t.Errorf("orders = %d, want 0", n)
	}
}

func TestCancelOrder_RestoresStock(t *testing.T) {
	reset(t)
	idA := seedProduct(t, "TSTA", 10000, 10)
	idB := seedProduct(t, "TSTB", 2500, 5)
	orders := order.NewRepo(pool)
	products := product.NewRepo(pool)

	orderID, err := orders.Create(ctx, order.CreateInput{
		Customer: "Andi",
		Items:    []order.ItemInput{item("TSTA", 3), item("TSTB", 2)},
	})
	if err != nil {
		t.Fatalf("create order: %v", err)
	}

	if err := orders.Cancel(ctx, orderID); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	if got := stockOf(t, idA); got != 10 {
		t.Errorf("stock A after cancel = %d, want 10", got)
	}
	if got := stockOf(t, idB); got != 5 {
		t.Errorf("stock B after cancel = %d, want 5", got)
	}

	o, err := orders.Get(ctx, orderID)
	if err != nil {
		t.Fatalf("get order: %v", err)
	}
	if o.Status != "CANCELLED" || o.CancelledAt == nil {
		t.Errorf("order = status %s cancelled_at %v, want CANCELLED and set", o.Status, o.CancelledAt)
	}

	ms, err := products.Movements(ctx, idA)
	if err != nil {
		t.Fatalf("movements: %v", err)
	}
	if len(ms) != 2 || ms[0].Type != "in" || ms[0].Qty != 3 || ms[1].Type != "out" {
		t.Fatalf("movements A = %+v, want [in 3, out 3]", ms)
	}
	if ms[0].Note == nil || *ms[0].Note != fmt.Sprintf("Order #%d cancelled", orderID) {
		t.Errorf("cancel movement note = %v", ms[0].Note)
	}

	if err := orders.Cancel(ctx, orderID); !errors.Is(err, order.ErrAlreadyCancelled) {
		t.Fatalf("second cancel error = %v, want ErrAlreadyCancelled", err)
	}
	if got := stockOf(t, idA); got != 10 {
		t.Errorf("stock A after second cancel = %d, want 10", got)
	}
	if n := movementCount(t, idA); n != 2 {
		t.Errorf("movements A after second cancel = %d, want 2", n)
	}
}

func TestCancelOrder_NotFound(t *testing.T) {
	reset(t)
	if err := order.NewRepo(pool).Cancel(ctx, 999); !errors.Is(err, order.ErrNotFound) {
		t.Fatalf("error = %v, want ErrNotFound", err)
	}
}

func TestCreateOrder_Concurrent_NoOversell(t *testing.T) {
	reset(t)
	id := seedProduct(t, "TSTA", 10000, 10)
	orders := order.NewRepo(pool)

	const workers = 20
	var (
		wg           sync.WaitGroup
		mu           sync.Mutex
		succeeded    int
		insufficient int
		unexpected   []error
	)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			_, err := orders.Create(ctx, order.CreateInput{
				Customer: fmt.Sprintf("Customer %d", n),
				Items:    []order.ItemInput{item("TSTA", 1)},
			})
			var ise *order.InsufficientStockError
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				succeeded++
			case errors.As(err, &ise):
				insufficient++
			default:
				unexpected = append(unexpected, err)
			}
		}(i)
	}
	wg.Wait()
	t.Logf("succeeded=%d insufficient=%d", succeeded, insufficient)

	if len(unexpected) > 0 {
		t.Fatalf("unexpected errors: %v", unexpected)
	}
	if succeeded != 10 || insufficient != 10 {
		t.Errorf("succeeded=%d insufficient=%d, want 10 and 10", succeeded, insufficient)
	}
	if got := stockOf(t, id); got != 0 {
		t.Errorf("final stock = %d, want 0", got)
	}
	if n := countRows(t, "sales_orders"); n != 10 {
		t.Errorf("orders = %d, want 10", n)
	}
	if n := movementCount(t, id); n != 10 {
		t.Errorf("movements = %d, want 10", n)
	}
}

func TestCancelOrder_Concurrent_OnlyOnce(t *testing.T) {
	reset(t)
	id := seedProduct(t, "TSTA", 10000, 10)
	orders := order.NewRepo(pool)

	orderID, err := orders.Create(ctx, order.CreateInput{
		Customer: "Andi",
		Items:    []order.ItemInput{item("TSTA", 4)},
	})
	if err != nil {
		t.Fatalf("create order: %v", err)
	}

	const workers = 5
	var (
		wg         sync.WaitGroup
		mu         sync.Mutex
		ok         int
		already    int
		unexpected []error
	)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := orders.Cancel(ctx, orderID)
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				ok++
			case errors.Is(err, order.ErrAlreadyCancelled):
				already++
			default:
				unexpected = append(unexpected, err)
			}
		}()
	}
	wg.Wait()
	t.Logf("ok=%d alreadyCancelled=%d", ok, already)

	if len(unexpected) > 0 {
		t.Fatalf("unexpected errors: %v", unexpected)
	}
	if ok != 1 || already != workers-1 {
		t.Errorf("ok=%d already=%d, want 1 and %d", ok, already, workers-1)
	}
	if got := stockOf(t, id); got != 10 {
		t.Errorf("final stock = %d, want 10 (restored exactly once)", got)
	}
	if n := movementCount(t, id); n != 2 {
		t.Errorf("movements = %d, want 2 (one out, one in)", n)
	}
}