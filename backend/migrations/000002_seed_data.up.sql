-- Produk (stock diisi dari movements di bawah supaya selalu konsisten)
INSERT INTO products (sku, name, price, is_active) VALUES
    ('SKU001', 'Kopi Arabica Gayo 250g',        85000, TRUE),
    ('SKU002', 'Teh Hijau Premium 100g',        45000, TRUE),
    ('SKU003', 'Gula Aren Cair 500ml',          32000, TRUE),
    ('SKU004', 'Minyak Goreng 2L',              38000, TRUE),
    ('SKU005', 'Beras Pandan Wangi 5kg',        78000, TRUE),
    ('SKU006', 'Mie Instan Goreng (Dus 40)',   105000, TRUE),
    ('SKU007', 'Susu UHT Full Cream 1L',        18500, TRUE),
    ('SKU008', 'Sabun Cuci Piring 800ml',       17500, TRUE),
    ('SKU009', 'Deterjen Bubuk 1.8kg',          42000, TRUE),
    ('SKU010', 'Tisu Wajah 250 Lembar',         14000, TRUE),
    ('SKU011', 'Botol Minum Stainless 500ml',   65000, FALSE),
    ('SKU012', 'Lampu LED 12W',                 22000, TRUE);

-- Order contoh (asumsi DB baru: id order = 1, 2, 3)
INSERT INTO sales_orders (customer, status, total, created_at, cancelled_at) VALUES
    ('Budi Santoso',   'CREATED',   281000, now() - interval '5 days', NULL),
    ('Siti Rahma',     'CREATED',   154000, now() - interval '3 days', NULL),
    ('Toko Maju Jaya', 'CANCELLED', 315000, now() - interval '2 days', now() - interval '45 hours');

INSERT INTO sales_order_items (order_id, sku, qty, unit_price)
SELECT o.id, v.sku, v.qty, p.price
FROM (VALUES
    ('Budi Santoso',   'SKU001', 2),
    ('Budi Santoso',   'SKU007', 6),
    ('Siti Rahma',     'SKU005', 1),
    ('Siti Rahma',     'SKU004', 2),
    ('Toko Maju Jaya', 'SKU006', 3)
) AS v(customer, sku, qty)
JOIN sales_orders o ON o.customer = v.customer
JOIN products p ON p.sku = v.sku;

-- Riwayat stok: stok awal, pengurangan karena order, pengembalian karena cancel
INSERT INTO stock_movements (product_id, type, qty, note, created_at)
SELECT p.id, v.type, v.qty, v.note, now() - v.ago
FROM (VALUES
    ('SKU001', 'in',  50, 'Initial stock',        interval '10 days'),
    ('SKU002', 'in',   8, 'Initial stock',        interval '10 days'),
    ('SKU003', 'in',  30, 'Restock',              interval '2 hours'),
    ('SKU004', 'in',  40, 'Initial stock',        interval '10 days'),
    ('SKU005', 'in',  25, 'Initial stock',        interval '10 days'),
    ('SKU006', 'in',  15, 'Initial stock',        interval '10 days'),
    ('SKU007', 'in',  60, 'Initial stock',        interval '10 days'),
    ('SKU008', 'in',   5, 'Initial stock',        interval '10 days'),
    ('SKU009', 'in',  20, 'Restock',              interval '1 day'),
    ('SKU011', 'in',  12, 'Initial stock',        interval '10 days'),
    ('SKU012', 'in',  10, 'Initial stock',        interval '10 days'),
    ('SKU001', 'out',  2, 'Order #1',             interval '5 days'),
    ('SKU007', 'out',  6, 'Order #1',             interval '5 days'),
    ('SKU005', 'out',  1, 'Order #2',             interval '3 days'),
    ('SKU004', 'out',  2, 'Order #2',             interval '3 days'),
    ('SKU006', 'out',  3, 'Order #3',             interval '2 days'),
    ('SKU006', 'in',   3, 'Order #3 cancelled',   interval '45 hours')
) AS v(sku, type, qty, note, ago)
JOIN products p ON p.sku = v.sku;

-- Hitung stok akhir dari movements
UPDATE products p
SET stock = COALESCE((
    SELECT SUM(CASE WHEN m.type = 'in' THEN m.qty ELSE -m.qty END)
    FROM stock_movements m
    WHERE m.product_id = p.id
), 0);