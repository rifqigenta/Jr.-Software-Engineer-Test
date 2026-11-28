# StockFlow

Aplikasi manajemen stok dan inventori. Bisa mengelola produk, menyesuaikan stok, membuat sales order,
dan membatalkan order. Halaman produk juga menampilkan ringkasan (total produk, produk aktif, nilai stok,
jumlah low stock).

**Stack:** Go, PostgreSQL, React, TypeScript (strict), Vite, Docker Compose

## Struktur

```
stockflow/
├── backend/
│   ├── cmd/server/        entrypoint
│   ├── internal/
│   │   ├── config/        konfigurasi env
│   │   ├── db/            koneksi + migration
│   │   ├── httpx/         helper JSON / error
│   │   ├── product/       produk dan stok
│   │   ├── order/         create, get, cancel
│   │   └── tests/         integration test
│   └── migrations/        skema + seed
├── frontend/
│   └── src/
│       ├── api/           client.ts, types.ts
│       ├── components/
│       ├── hooks/
│       ├── lib/           fungsi murni + test Vitest
│       └── pages/
├── docker/initdb/         membuat database untuk test
├── docker-compose.yml
└── README.md
```

## Kebutuhan

- Docker
- Go 1.25+
- Node.js 20.19+ atau 22+

## Menjalankan

```bash
# database (sekaligus menjalankan migration dan seed)
docker compose up -d

# backend -> http://localhost:8080
cd backend
go run ./cmd/server

# frontend -> http://localhost:5173
cd frontend
npm install
npm run dev
```

Jalankan backend dari folder `backend`, karena path migration-nya relatif.

Seed berisi 12 produk dan 3 order. Untuk mereset data:

```bash
docker compose down -v
docker compose up -d
```

Konfigurasi (opsional, default sudah cukup untuk lokal):

| Variabel            | Default                                                                            |
| ------------------- | ---------------------------------------------------------------------------------- |
| `PORT`              | `8080`                                                                             |
| `DATABASE_URL`      | `postgres://stockflow:stockflow_dev@localhost:5434/stockflow?sslmode=disable`      |
| `MIGRATIONS_DIR`    | `migrations`                                                                       |
| `TEST_DATABASE_URL` | `postgres://stockflow:stockflow_dev@localhost:5434/stockflow_test?sslmode=disable` |

Postgres dipetakan ke port 5434 supaya tidak bentrok dengan instalasi lokal di port 5432.

## Test

Test backend berjalan di PostgreSQL asli (`stockflow_test`). Database ini dibuat otomatis pada volume Docker
yang baru. Kalau volume sudah ada sebelumnya:

```bash
docker exec stockflow-postgres psql -U stockflow -c "CREATE DATABASE stockflow_test OWNER stockflow;"
```

```bash
cd backend
go test ./... -count=1
go test -race ./... -count=1
```

`-race` membutuhkan CGO / compiler C (di Windows lebih mudah lewat WSL).

Yang dicakup test backend:

- stok in/out mengubah stok dan menulis stock movement
- stok tidak cukup mengembalikan 409 dan tidak ada data yang berubah
- order bersamaan tidak bisa menyebabkan oversell
- cancel bersamaan hanya mengembalikan stok satu kali
- cancel mengembalikan stok dan menulis movement
- validasi input

```bash
cd frontend
npm test
npm run build
npm run lint
```

Test frontend (Vitest) hanya mencakup fungsi murni: formatting, status stok, validasi quantity dan form
order, serta perhitungan summary. Belum ada test untuk komponen.

## API

Format error:

```json
{ "error": { "code": "INSUFFICIENT_STOCK", "message": "insufficient stock", "details": { "sku": "SKU001", "available": 30, "requested": 999 } } }
```

| Method | Endpoint                             | Keterangan                                         |
| ------ | ------------------------------------ | -------------------------------------------------- |
| GET    | `/api/products?search=&page=&limit=` | daftar produk (limit maksimal 100)                 |
| POST   | `/api/products`                      | buat produk (201)                                  |
| PUT    | `/api/products/{id}`                 | update produk (404 jika tidak ditemukan)           |
| DELETE | `/api/products/{id}`                 | hapus produk (204, atau 409 `PRODUCT_HAS_HISTORY`) |
| POST   | `/api/products/{id}/stock`           | stok masuk / keluar                                |
| GET    | `/api/products/{id}/movements`       | riwayat stok, terbaru dulu                         |
| POST   | `/api/orders`                        | buat order                                         |
| GET    | `/api/orders/{id}`                   | detail order                                       |
| POST   | `/api/orders/{id}/cancel`            | batalkan order (409 jika sudah dibatalkan)         |
| GET    | `/api/health`                        | health check                                       |

`GET /api/products` juga menerima parameter opsional `status` (`active`, `inactive`, `low`) yang dipakai
tombol filter di UI.

### Contoh

```bash
# produk
curl "localhost:8080/api/products?search=kopi&page=1&limit=10"
curl "localhost:8080/api/products?status=low"
curl -X POST localhost:8080/api/products -H "Content-Type: application/json" -d '{"sku":"SKU100","name":"Gula Pasir 1kg","price":16000}'
curl -X PUT localhost:8080/api/products/1 -H "Content-Type: application/json" -d '{"sku":"SKU001","name":"Kopi Arabica Gayo 250g","price":87000}'
curl -X DELETE localhost:8080/api/products/13

# stok
curl -X POST localhost:8080/api/products/1/stock -H "Content-Type: application/json" -d '{"type":"in","qty":10,"note":"Restock"}'
curl -X POST localhost:8080/api/products/1/stock -H "Content-Type: application/json" -d '{"type":"out","qty":999999}'
curl localhost:8080/api/products/1/movements

# order
curl -X POST localhost:8080/api/orders -H "Content-Type: application/json" -d '{"customer":"Budi","items":[{"sku":"SKU001","qty":2},{"sku":"SKU007","qty":1}]}'
curl localhost:8080/api/orders/1
curl -X POST localhost:8080/api/orders/1/cancel
```

Request `out` di atas mengembalikan 409 `INSUFFICIENT_STOCK`. Membatalkan order dua kali mengembalikan 409
`ORDER_ALREADY_CANCELLED`. Di Windows PowerShell gunakan `curl.exe`, atau jalankan lewat Git Bash / WSL.

## Keputusan teknis

- Perubahan stok (adjust, buat order, cancel) berjalan dalam satu transaksi database. Baris produk dikunci
  dengan `SELECT ... FOR UPDATE` sebelum stok dicek, sehingga request bersamaan tidak bisa menyebabkan
  oversell. `CHECK (stock >= 0)` pada tabel menjadi pengaman kedua.
- Order dengan beberapa item mengunci produk berdasarkan urutan SKU, supaya dua order tidak saling deadlock.
- Harga dan total dihitung di server. Client hanya mengirim `sku` dan `qty`; request yang menyertakan harga
  akan ditolak dengan 400. Harga disimpan sebagai integer (Rupiah).
- Cancel mengunci baris order, mengembalikan stok, dan menulis movement `in` dalam satu transaksi. Cancel
  kedua mendapat 409.
- Produk yang punya riwayat stok tidak bisa dihapus (409 `PRODUCT_HAS_HISTORY`).
- Produk inactive tidak bisa dipesan (400). Ini tidak ada di spec, melainkan keputusan saya sendiri.
- Migration memakai golang-migrate. Docker Compose menjalankannya (termasuk seed) lewat container
  `migrate`. Backend juga menjalankannya saat start, dan tidak melakukan apa-apa jika sudah terapply.
- Frontend: semua request lewat `api/client.ts`, tipe ada di `api/types.ts`, tanpa `any` untuk data domain.
  Validasi dan formatting berupa fungsi biasa di `lib/`. Halaman produk mengabaikan response dari request
  yang sudah usang, jadi pencarian lama yang lambat tidak menimpa hasil yang lebih baru. Tidak memakai
  library state atau UI tambahan.
- Summary cards: kontrak API tidak punya endpoint summary, jadi angkanya dihitung di frontend dari
  `GET /api/products` (semua halaman, 100 per request). Low stock adalah `stock <= 10`, sama dengan filter
  `low` di backend (produk inactive ikut dihitung).

## Yang bisa ditingkatkan

- Endpoint `GET /api/summary`. Memuat semua produk di browser tidak scalable.
- UI untuk membuat, mengedit, dan menghapus produk, serta melihat riwayat stok (saat ini hanya lewat API).
- Halaman daftar order. Create Order hanya memuat 100 produk aktif pertama.
- `Idempotency-Key` pada `POST /api/orders`.
- Dockerfile untuk seluruh stack dan CI untuk menjalankan test.
- Test handler HTTP dan test komponen React.
- Autentikasi dan logging yang lebih baik.
