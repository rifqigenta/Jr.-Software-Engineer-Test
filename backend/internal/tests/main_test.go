package tests

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"stockflow/backend/internal/db"
)

var (
	ctx  = context.Background()
	pool *pgxpool.Pool
)

func testDatabaseURL() string {
	if v := os.Getenv("TEST_DATABASE_URL"); v != "" {
		return v
	}
	return "postgres://stockflow:stockflow_dev@localhost:5434/stockflow_test?sslmode=disable"
}

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}

func TestMain(m *testing.M) {
	url := testDatabaseURL()

	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		fail("invalid TEST_DATABASE_URL: %v", err)
	}
	if !strings.HasSuffix(cfg.ConnConfig.Database, "_test") {
		fail("refusing to run: database %q must end with _test", cfg.ConnConfig.Database)
	}

	if err := db.Migrate(url, "../../migrations"); err != nil {
		fail("migrate test db: %v\n(pastikan docker compose up -d dan database stockflow_test sudah dibuat)", err)
	}
	pool, err = db.Connect(ctx, url)
	if err != nil {
		fail("connect test db: %v", err)
	}

	code := m.Run()
	pool.Close()
	os.Exit(code)
}

func reset(t *testing.T) {
	t.Helper()
	_, err := pool.Exec(ctx,
		`TRUNCATE sales_order_items, sales_orders, stock_movements, products RESTART IDENTITY CASCADE`)
	if err != nil {
		t.Fatalf("reset db: %v", err)
	}
}

func seedProduct(t *testing.T, sku string, price, stock int) int {
	t.Helper()
	var id int
	err := pool.QueryRow(ctx,
		`INSERT INTO products (sku, name, price, stock) VALUES ($1, $1, $2, $3) RETURNING id`,
		sku, price, stock).Scan(&id)
	if err != nil {
		t.Fatalf("seed product %s: %v", sku, err)
	}
	return id
}

func stockOf(t *testing.T, productID int) int {
	t.Helper()
	var s int
	if err := pool.QueryRow(ctx, `SELECT stock FROM products WHERE id = $1`, productID).Scan(&s); err != nil {
		t.Fatalf("read stock: %v", err)
	}
	return s
}

func movementCount(t *testing.T, productID int) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM stock_movements WHERE product_id = $1`, productID).Scan(&n); err != nil {
		t.Fatalf("count movements: %v", err)
	}
	return n
}