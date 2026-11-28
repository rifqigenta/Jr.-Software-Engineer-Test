package product

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

const selectProduct = `
SELECT p.id, p.sku, p.name, p.price, p.stock, p.is_active, p.created_at,
       (SELECT MAX(m.created_at) FROM stock_movements m WHERE m.product_id = p.id)
FROM products p`

type scanner interface {
	Scan(dest ...any) error
}

func scanProduct(s scanner) (Product, error) {
	var p Product
	err := s.Scan(&p.ID, &p.SKU, &p.Name, &p.Price, &p.Stock, &p.IsActive, &p.CreatedAt, &p.LastMovementAt)
	return p, err
}

func pgCode(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code
	}
	return ""
}

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func statusClause(status string) string {
	switch status {
	case "active":
		return " AND is_active"
	case "inactive":
		return " AND NOT is_active"
	case "low":
		return " AND stock <= 10"
	}
	return ""
}

func (r *Repo) List(ctx context.Context, search, status string, page, limit int) ([]Product, int, error) {
	pattern := "%" + likeEscaper.Replace(search) + "%"
	filter := ` WHERE (sku ILIKE $1 OR name ILIKE $1)` + statusClause(status)

	var total int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM products`+filter, pattern).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.pool.Query(ctx,
		selectProduct+filter+` ORDER BY p.id LIMIT $2 OFFSET $3`,
		pattern, limit, (page-1)*limit)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	products := []Product{}
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, 0, err
		}
		products = append(products, p)
	}
	return products, total, rows.Err()
}

func (r *Repo) Get(ctx context.Context, id int) (Product, error) {
	p, err := scanProduct(r.pool.QueryRow(ctx, selectProduct+` WHERE p.id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Product{}, ErrNotFound
	}
	return p, err
}

func (r *Repo) Create(ctx context.Context, in Input) (Product, error) {
	isActive := true
	if in.IsActive != nil {
		isActive = *in.IsActive
	}

	var id int
	err := r.pool.QueryRow(ctx,
		`INSERT INTO products (sku, name, price, is_active) VALUES ($1, $2, $3, $4) RETURNING id`,
		in.SKU, in.Name, *in.Price, isActive).Scan(&id)
	if err != nil {
		if pgCode(err) == "23505" {
			return Product{}, ErrSKUExists
		}
		return Product{}, err
	}
	return r.Get(ctx, id)
}

func (r *Repo) Update(ctx context.Context, id int, in Input) (Product, error) {
	tag, err := r.pool.Exec(ctx,
		`UPDATE products SET sku = $1, name = $2, price = $3, is_active = COALESCE($4, is_active) WHERE id = $5`,
		in.SKU, in.Name, *in.Price, in.IsActive, id)
	if err != nil {
		switch pgCode(err) {
		case "23505":
			return Product{}, ErrSKUExists
		case "23503":
			return Product{}, ErrSKUInUse
		}
		return Product{}, err
	}
	if tag.RowsAffected() == 0 {
		return Product{}, ErrNotFound
	}
	return r.Get(ctx, id)
}

func (r *Repo) Delete(ctx context.Context, id int) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM products WHERE id = $1`, id)
	if err != nil {
		if pgCode(err) == "23503" {
			return ErrHasHistory
		}
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}