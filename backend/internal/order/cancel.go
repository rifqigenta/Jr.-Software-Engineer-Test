package order

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"

	"stockflow/backend/internal/httpx"
)

var ErrAlreadyCancelled = errors.New("order already cancelled")

func (r *Repo) Cancel(ctx context.Context, id int) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var status string
	err = tx.QueryRow(ctx, `SELECT status FROM sales_orders WHERE id = $1 FOR UPDATE`, id).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if status == "CANCELLED" {
		return ErrAlreadyCancelled
	}

	rows, err := tx.Query(ctx,
		`SELECT p.id, i.qty FROM sales_order_items i
		 JOIN products p ON p.sku = i.sku
		 WHERE i.order_id = $1 ORDER BY i.sku`, id)
	if err != nil {
		return err
	}
	type line struct{ productID, qty int }
	var lines []line
	for rows.Next() {
		var l line
		if err := rows.Scan(&l.productID, &l.qty); err != nil {
			rows.Close()
			return err
		}
		lines = append(lines, l)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	note := fmt.Sprintf("Order #%d cancelled", id)
	for _, l := range lines {
		if _, err := tx.Exec(ctx,
			`UPDATE products SET stock = stock + $1 WHERE id = $2`, l.qty, l.productID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO stock_movements (product_id, type, qty, note) VALUES ($1, 'in', $2, $3)`,
			l.productID, l.qty, note); err != nil {
			return err
		}
	}

	if _, err := tx.Exec(ctx,
		`UPDATE sales_orders SET status = 'CANCELLED', cancelled_at = now() WHERE id = $1`, id); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (h *Handler) cancel(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		badRequest(w, "invalid order id")
		return
	}
	if err := h.repo.Cancel(r.Context(), id); err != nil {
		writeErr(w, err)
		return
	}
	o, err := h.repo.Get(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, o)
}