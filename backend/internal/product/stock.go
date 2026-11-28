package product

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"stockflow/backend/internal/httpx"
)

const maxQty = 1_000_000

type InsufficientStockError struct {
	SKU       string
	Available int
}

func (e *InsufficientStockError) Error() string {
	return fmt.Sprintf("insufficient stock for %s: available %d", e.SKU, e.Available)
}

type Movement struct {
	ID        int       `json:"id"`
	ProductID int       `json:"product_id"`
	Type      string    `json:"type"`
	Qty       int       `json:"qty"`
	Note      *string   `json:"note"`
	CreatedAt time.Time `json:"created_at"`
}

type MovementsResponse struct {
	Data []Movement `json:"data"`
}

type StockInput struct {
	Type string  `json:"type"`
	Qty  *int    `json:"qty"`
	Note *string `json:"note"`
}

func (in *StockInput) Validate() string {
	if in.Type != "in" && in.Type != "out" {
		return `type must be "in" or "out"`
	}
	if in.Qty == nil || *in.Qty < 1 || *in.Qty > maxQty {
		return fmt.Sprintf("qty must be an integer between 1 and %d", maxQty)
	}
	if in.Note != nil {
		n := strings.TrimSpace(*in.Note)
		if n == "" {
			in.Note = nil
		} else {
			in.Note = &n
		}
	}
	return ""
}

func (r *Repo) AdjustStock(ctx context.Context, id int, in StockInput) (Product, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Product{}, err
	}
	defer tx.Rollback(ctx) 

	var sku string
	var stock int
	err = tx.QueryRow(ctx, `SELECT sku, stock FROM products WHERE id = $1 FOR UPDATE`, id).Scan(&sku, &stock)
	if errors.Is(err, pgx.ErrNoRows) {
		return Product{}, ErrNotFound
	}
	if err != nil {
		return Product{}, err
	}

	delta := *in.Qty
	if in.Type == "out" {
		if stock < *in.Qty {
			return Product{}, &InsufficientStockError{SKU: sku, Available: stock}
		}
		delta = -delta
	}

	if _, err := tx.Exec(ctx, `UPDATE products SET stock = stock + $1 WHERE id = $2`, delta, id); err != nil {
		return Product{}, err
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO stock_movements (product_id, type, qty, note) VALUES ($1, $2, $3, $4)`,
		id, in.Type, *in.Qty, in.Note); err != nil {
		return Product{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Product{}, err
	}
	return r.Get(ctx, id)
}

func (r *Repo) Movements(ctx context.Context, id int) ([]Movement, error) {
	var exists bool
	if err := r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM products WHERE id = $1)`, id).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrNotFound
	}

	rows, err := r.pool.Query(ctx,
		`SELECT id, product_id, type, qty, note, created_at
		 FROM stock_movements WHERE product_id = $1
		 ORDER BY created_at DESC, id DESC`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	movements := []Movement{}
	for rows.Next() {
		var m Movement
		if err := rows.Scan(&m.ID, &m.ProductID, &m.Type, &m.Qty, &m.Note, &m.CreatedAt); err != nil {
			return nil, err
		}
		movements = append(movements, m)
	}
	return movements, rows.Err()
}

func (h *Handler) adjustStock(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		badRequest(w, "invalid product id")
		return
	}
	var in StockInput
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		badRequest(w, "invalid JSON body (qty must be an integer)")
		return
	}
	if msg := in.Validate(); msg != "" {
		badRequest(w, msg)
		return
	}

	p, err := h.repo.AdjustStock(r.Context(), id, in)
	if err != nil {
		var ise *InsufficientStockError
		if errors.As(err, &ise) {
			httpx.WriteError(w, http.StatusConflict, "INSUFFICIENT_STOCK", "insufficient stock", map[string]any{
				"sku":       ise.SKU,
				"available": ise.Available,
				"requested": *in.Qty,
			})
			return
		}
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, p)
}

func (h *Handler) movements(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		badRequest(w, "invalid product id")
		return
	}
	movements, err := h.repo.Movements(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, MovementsResponse{Data: movements})
}