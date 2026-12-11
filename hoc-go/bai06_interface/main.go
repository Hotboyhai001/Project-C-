// Bài 6: Interface (≈ class trừu tượng có hàm virtual thuần ảo)
// Chạy: go run ./bai06_interface
package main

import "fmt"

// Interface = danh sách method. Ai có đủ các method này thì TỰ ĐỘNG thỏa mãn interface,
// KHÔNG cần viết "implements" hay ": public ..." như C++.
type KhoTien interface {
	LaySoDu(id int64) int64
}

// Cài đặt 1: lưu trong bộ nhớ
type KhoBoNho struct{ data map[int64]int64 }

func (k KhoBoNho) LaySoDu(id int64) int64 { return k.data[id] }

// Cài đặt 2: giả lập (dùng khi test)
type KhoGia struct{}

func (KhoGia) LaySoDu(id int64) int64 { return 999 }

// Hàm này chỉ biết interface, không cần biết là kho thật hay giả
func inSoDu(k KhoTien, id int64) {
	fmt.Println("Số dư của", id, "là", k.LaySoDu(id))
}

func main() {
	inSoDu(KhoBoNho{data: map[int64]int64{1: 100}}, 1)
	inSoDu(KhoGia{}, 1)
	// Trong Simple Bank: "Store" là interface.
	// SQLStore = kho thật (Postgres). Phần 2 sẽ tạo MockStore = kho giả để test API.
}
