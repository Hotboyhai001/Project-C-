// Bài 4: Struct, method, con trỏ (Go KHÔNG có class)
// Chạy: go run ./bai04_struct
package main

import "fmt"

// Giống struct trong C++. Đây chính là kiểu Account trong db/sqlc/models.go
type Account struct {
	ID       int64
	Owner    string
	Balance  int64
	Currency string
}

// METHOD: hàm gắn vào struct. (a Account) gọi là "receiver", giống "this"
func (a Account) InThongTin() {
	fmt.Printf("#%d %s: %d %s\n", a.ID, a.Owner, a.Balance, a.Currency)
}

// Receiver là CON TRỎ (*Account) => sửa được struct gốc
// Nếu viết (a Account) thì chỉ sửa trên bản sao, giống truyền tham trị trong C++
func (a *Account) NapTien(soTien int64) {
	a.Balance += soTien // Go tự hiểu, KHÔNG cần viết a->Balance
}

// Không có constructor. Quy ước: viết hàm NewXxx
func NewAccount(owner string) *Account {
	return &Account{Owner: owner, Currency: "VND"} // trả về địa chỉ là an toàn, Go có bộ dọn rác
}

// ----- Embedding (nhúng): thay cho kế thừa -----
type Nguoi struct{ Ten string }

func (n Nguoi) ChaoHoi() { fmt.Println("Chào, tôi là", n.Ten) }

type KhachHang struct {
	Nguoi      // nhúng: KhachHang "có sẵn" field Ten và method ChaoHoi
	SoTaiKhoan int
}

func main() {
	acc := Account{ID: 1, Owner: "hai", Balance: 100, Currency: "USD"}
	acc.InThongTin()

	acc.NapTien(50) // Go tự lấy &acc
	acc.InThongTin()

	p := NewAccount("toan")
	p.NapTien(1000)
	p.InThongTin()

	kh := KhachHang{Nguoi: Nguoi{Ten: "Lan"}, SoTaiKhoan: 123}
	kh.ChaoHoi() // gọi thẳng method của Nguoi
	// Simple Bank dùng đúng kỹ thuật này: SQLStore nhúng *Queries
}

// Viết HOA chữ cái đầu (Account, NapTien) = public, dùng được từ package khác
// Viết thường (rutTien, soDu)            = private, chỉ dùng trong package
