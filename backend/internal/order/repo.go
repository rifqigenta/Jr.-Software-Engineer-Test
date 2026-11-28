package order

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

type lockedProduct struct {
	id     int
	price  int
	stock  int
	active bool
}

func (r *Repo) Create(ctx context.Context, in CreateInput) (int, error) {
	skus := make([]string, len(in.Items))
	for i, it := range in.Items {
		skus[i] = it.SKU
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx,
		`SELECT id, sku, price, stock, is_active FROM products
		 WHERE sku = ANY($1) ORDER BY sku FOR UPDATE`, skus)
	if err != nil {
		return 0, err
	}
	products := make(map[string]lockedProduct, len(skus))
	for rows.Next() {
		var sku string
		var p lockedProduct
		if err := rows.Scan(&p.id, &sku, &p.price, &p.stock, &p.active); err != nil {
			rows.Close()
			return 0, err
		}
		products[sku] = p
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}

	var total int64
	for _, it := range in.Items {
		p, ok := products[it.SKU]
		if !ok {
			return 0, &ValidationError{Msg: "unknown sku: " + it.SKU}
		}
		if !p.active {
			return 0, &ValidationError{Msg: "product is inactive: " + it.SKU}
		}
		total += int64(p.price) * int64(it.Qty)
	}
	if total > maxTotal {
		return 0, &ValidationError{Msg: "order total is too large"}
	}

	for _, it := range in.Items {
		if p := products[it.SKU]; p.stock < it.Qty {
			return 0, &InsufficientStockError{SKU: it.SKU, Available: p.stock, Requested: it.Qty}
		}
	}

	var orderID int
	err = tx.QueryRow(ctx,
		`INSERT INTO sales_orders (customer, total) VALUES ($1, $2) RETURNING id`,
		in.Customer, int(total)).Scan(&orderID)
	if err != nil {
		return 0, err
	}

	note := fmt.Sprintf("Order #%d", orderID)
	for _, it := range in.Items {
		p := products[it.SKU]
		if _, err := tx.Exec(ctx,
			`INSERT INTO sales_order_items (order_id, sku, qty, unit_price) VALUES ($1, $2, $3, $4)`,
			orderID, it.SKU, it.Qty, p.price); err != nil {
			return 0, err
		}
		if _, err := tx.Exec(ctx,
			`UPDATE products SET stock = stock - $1 WHERE id = $2`, it.Qty, p.id); err != nil {
			return 0, err
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO stock_movements (product_id, type, qty, note) VALUES ($1, 'out', $2, $3)`,
			p.id, it.Qty, note); err != nil {
			return 0, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return orderID, nil
}

func (r *Repo) Get(ctx context.Context, id int) (Order, error) {
	var o Order
	err := r.pool.QueryRow(ctx,
		`SELECT id, customer, status, total, created_at, cancelled_at FROM sales_orders WHERE id = $1`, id).
		Scan(&o.ID, &o.Customer, &o.Status, &o.Total, &o.CreatedAt, &o.CancelledAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Order{}, ErrNotFound
	}
	if err != nil {
		return Order{}, err
	}

	rows, err := r.pool.Query(ctx,
		`SELECT i.sku, p.name, i.qty, i.unit_price
		 FROM sales_order_items i JOIN products p ON p.sku = i.sku
		 WHERE i.order_id = $1 ORDER BY i.id`, id)
	if err != nil {
		return Order{}, err
	}
	defer rows.Close()

	o.Items = []Item{}
	for rows.Next() {
		var it Item
		if err := rows.Scan(&it.SKU, &it.Name, &it.Qty, &it.UnitPrice); err != nil {
			return Order{}, err
		}
		o.Items = append(o.Items, it)
	}
	return o, rows.Err()
}