# Học Go cấp tốc (cho người đã biết C++)

Học xong 8 bài này (khoảng 2–3 buổi) là đọc được code Simple Bank.

| Bài | Nội dung | Lệnh chạy |
|---|---|---|
| 1 | Hello world, package, import | `go run ./bai01_hello` |
| 2 | Biến, `:=`, if, for | `go run ./bai02_bien` |
| 3 | Hàm trả nhiều giá trị, **xử lý lỗi `err != nil`** | `go run ./bai03_ham_loi` |
| 4 | Struct, method, con trỏ, embedding | `go run ./bai04_struct` |
| 5 | Slice (≈ vector), map | `go run ./bai05_slice_map` |
| 6 | Interface | `go run ./bai06_interface` |
| 7 | Goroutine, channel (chạy song song) | `go run ./bai07_goroutine` |
| 8 | Viết test | `go test -v ./bai08_test` |

## Bảng tra nhanh C++ → Go

| C++ | Go |
|---|---|
| `int x = 5;` | `x := 5` |
| `long long` | `int64` |
| `std::string` | `string` |
| `std::vector<int>` | `[]int` |
| `std::unordered_map<string,int>` | `map[string]int` |
| `nullptr` | `nil` |
| `while (x) {}` | `for x {}` |
| `class` + method | `struct` + `func (a *Account) Ten()` |
| kế thừa | embedding (nhúng struct) |
| class trừu tượng | `interface` (không cần khai báo "implements") |
| `try / catch` | trả về `error`, kiểm tra `if err != nil` |
| `std::thread` | `go tenHam()` |
| `public` / `private` | Viết HOA / viết thường chữ cái đầu |

## Cách học
1. Đọc từng file `main.go`, các chú thích đã giải thích từng dòng.
2. Chạy nó.
3. **Sửa thử**: đổi số, cố tình viết sai để xem Go báo lỗi gì.

Muốn học thêm thì làm bài tập tương tác trên trang chính thức (tiếng Anh): https://go.dev/tour

Xong thì quay lại `../simplebank/README.md`.
