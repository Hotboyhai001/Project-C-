// Bài 2: Biến, kiểu dữ liệu, if, for
// Chạy: go run ./bai02_bien
package main

import "fmt"

func main() {
	// ----- Khai báo biến -----
	// C++: int a = 10;
	var a int = 10 // cách đầy đủ: var tên kiểu = giá trị
	var b = 20     // tự đoán kiểu (như auto trong C++)
	c := 30        // cách NGẮN, hay dùng nhất (chỉ dùng được trong hàm)

	var ten string = "Hai"
	soDu := int64(1000) // int64 giống long long
	coTien := true      // bool

	fmt.Println(a, b, c, ten, soDu, coTien)

	// Biến chưa gán giá trị sẽ có "giá trị 0": int=0, string="", bool=false
	var x int
	var s string
	fmt.Printf("x=%d, s=%q\n", x, s)

	// ----- if: KHÔNG có ngoặc tròn, BẮT BUỘC có ngoặc nhọn -----
	if soDu > 500 {
		fmt.Println("Giàu")
	} else if soDu > 0 {
		fmt.Println("Bình thường")
	} else {
		fmt.Println("Hết tiền")
	}

	// ----- for: Go CHỈ có for, không có while -----
	for i := 0; i < 3; i++ { // như C++
		fmt.Println("i =", i)
	}

	n := 0
	for n < 3 { // đây chính là while (n < 3)
		n++
	}
	fmt.Println("n =", n)

	// Lưu ý: khai báo biến mà KHÔNG dùng => Go báo LỖI biên dịch (C++ chỉ cảnh báo)
}
