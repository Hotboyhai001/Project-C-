# Simple Bank — học từng bước (Phần 1: Database)

Làm lại theo khóa học [techschool/simplebank](https://github.com/techschool/simplebank) bằng **Go + PostgreSQL**.

## Cấu trúc thư mục

```
simplebank/
├── db/
│   ├── migration/   # Bài 1-2: file SQL tạo/xóa bảng
│   ├── query/       # Bài 3: câu SQL bạn tự viết
│   └── sqlc/        # Bài 3: code Go do sqlc SINH RA + store.go (Bài 5) + test (Bài 4)
├── util/random.go   # Bài 4: tạo dữ liệu ngẫu nhiên cho test
├── sqlc.yaml
└── Makefile
```

## Chuẩn bị máy

Cài: Go, Docker, `make`, rồi:

```bash
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
```

## Chạy thử

```bash
make postgres     # bật Postgres trong Docker
make createdb     # tạo DB simple_bank
make migrateup    # tạo bảng
make sqlc         # sinh code Go từ SQL
make test         # chạy test
```

---

## Bài 1 — Thiết kế database

3 bảng:

| Bảng | Ý nghĩa |
|---|---|
| `accounts` | tài khoản: chủ, số dư, loại tiền |
| `entries` | mỗi lần số dư thay đổi (+ hoặc −) |
| `transfers` | mỗi lần chuyển tiền A → B (amount phải > 0) |

Một lần chuyển 10$ từ A sang B tạo ra: 1 `transfer`, 2 `entries` (−10 cho A, +10 cho B), và cập nhật 2 `accounts`.

👉 Xem `db/migration/000001_init_schema.up.sql`.

## Bài 2 — Migration

Migration = "lịch sử phiên bản" của DB. Mỗi phiên bản có file `up` (áp dụng) và `down` (hoàn tác).

```bash
migrate create -ext sql -dir db/migration -seq init_schema   # tạo cặp file mới
make migrateup / make migratedown
```

## Bài 3 — CRUD bằng sqlc

Thay vì tự viết code Go gọi SQL, bạn viết SQL trong `db/query/*.sql` kèm chú thích:

```sql
-- name: GetAccount :one
SELECT * FROM accounts WHERE id = $1 LIMIT 1;
```

- `:one` → trả 1 dòng, `:many` → trả danh sách, `:exec` → không trả gì.

Chạy `make sqlc` → sqlc sinh ra hàm `GetAccount(ctx, id) (Account, error)` trong `db/sqlc/`. **Đừng sửa tay các file `*.sql.go`, `models.go`, `db.go`, `querier.go`** — sửa SQL rồi sinh lại.

## Bài 4 — Unit test

- `main_test.go`: `TestMain` mở kết nối DB một lần cho mọi test.
- `account_test.go`: test từng hàm CRUD, dùng `util.Random*` để mỗi lần chạy có dữ liệu khác nhau.
- Thư viện `testify/require` giúp kiểm tra gọn: `require.NoError(t, err)`, `require.Equal(t, a, b)`.

## Bài 5 — Transaction chuyển tiền (bài quan trọng nhất)

`db/sqlc/store.go`:

1. `execTx` mở transaction → chạy hàm → lỗi thì `ROLLBACK`, ổn thì `COMMIT`.
2. `TransferTx` làm 5 bước trong **một** transaction: tạo transfer, 2 entries, cộng/trừ 2 số dư.

### Bẫy 1: cập nhật số dư sai khi chạy song song
Nếu làm "đọc số dư → tính → ghi lại", hai request cùng lúc sẽ đọc cùng số cũ và ghi đè nhau.
✅ Giải pháp: `UPDATE accounts SET balance = balance + $amount` (query `AddAccountBalance`) — Postgres tự khóa dòng.

### Bẫy 2: Deadlock
Request 1 chuyển A→B (khóa A, chờ B), request 2 chuyển B→A (khóa B, chờ A) → kẹt mãi.
✅ Giải pháp: **luôn cập nhật tài khoản có ID nhỏ hơn trước** (xem `if arg.FromAccountID < arg.ToAccountID`).

`store_test.go` kiểm tra cả hai: `TestTransferTx` chạy 5 goroutine cùng lúc, `TestTransferTxDeadlock` chuyển qua lại 10 lần.

### 🧪 Bài tập tự làm
1. Đổi `if` chống deadlock thành luôn cập nhật `From` trước, chạy `make test` → xem `TestTransferTxDeadlock` báo lỗi `deadlock detected`. Rồi sửa lại.
2. Viết `entry_test.go` và `transfer_test.go` giống `account_test.go`.
3. Thêm cột mới vào bảng (tạo migration `000002_...`), sửa query, chạy `make sqlc`.

---

## Phần tiếp theo (sẽ học sau)
- Phần 2: REST API với Gin, đọc config bằng Viper, mock DB bằng gomock
- Phần 3: bảng `users`, mã hóa mật khẩu bcrypt, đăng nhập bằng JWT/PASETO
- Phần 4: Docker, GitHub Actions CI, deploy
