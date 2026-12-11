// Bài 3: Hàm và xử lý lỗi (QUAN TRỌNG — Simple Bank dùng khắp nơi)
// Chạy: go run ./bai03_ham_loi
package main

import (
	"errors"
	"fmt"
)

// C++: int cong(int a, int b)
// Go:  kiểu viết SAU tên biến, kiểu trả về viết SAU ngoặc
func cong(a int, b int) int {
	return a + b
}

// Go cho phép trả về NHIỀU giá trị cùng lúc
func chiaLayDu(a, b int) (int, int) {
	return a / b, a % b
}

// Go KHÔNG có try/catch. Thay vào đó: hàm trả về thêm 1 giá trị kiểu error.
// error == nil nghĩa là "không có lỗi" (nil giống nullptr)
func rutTien(soDu, soTien int64) (int64, error) {
	if soTien <= 0 {
		return 0, errors.New("số tiền phải lớn hơn 0")
	}
	if soTien > soDu {
		return 0, fmt.Errorf("không đủ tiền: có %d, cần %d", soDu, soTien)
	}
	return soDu - soTien, nil // nil = không lỗi
}

func main() {
	fmt.Println(cong(2, 3))

	thuong, du := chiaLayDu(17, 5)
	fmt.Println("17/5 =", thuong, "dư", du)

	// Mẫu code bạn sẽ thấy HÀNG TRĂM lần trong Simple Bank:
	soDuMoi, err := rutTien(1000, 300)
	if err != nil {
		fmt.Println("Lỗi:", err)
		return
	}
	fmt.Println("Số dư mới:", soDuMoi)

	_, err = rutTien(1000, 5000) // dấu _ = bỏ qua giá trị không cần
	if err != nil {
		fmt.Println("Lỗi:", err)
	}
}
