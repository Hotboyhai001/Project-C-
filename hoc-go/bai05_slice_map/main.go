// Bài 5: Slice (≈ vector) và Map (≈ unordered_map)
// Chạy: go run ./bai05_slice_map
package main

import "fmt"

func main() {
	// ----- Slice: mảng động, giống std::vector -----
	tien := []string{"USD", "EUR"}
	tien = append(tien, "VND") // như push_back
	fmt.Println(tien, "độ dài:", len(tien))
	fmt.Println("phần tử đầu:", tien[0])
	fmt.Println("cắt [1:3]:", tien[1:3]) // lấy từ vị trí 1 đến trước 3

	so := make([]int, 3) // vector<int> so(3);
	fmt.Println(so)

	// Duyệt: range trả về (vị trí, giá trị)
	for i, t := range tien {
		fmt.Println(i, t)
	}

	// ----- Map -----
	soDu := map[string]int64{"hai": 100, "lan": 250}
	soDu["toan"] = 500
	fmt.Println(soDu["hai"])

	// Kiểm tra key có tồn tại không
	if v, ok := soDu["minh"]; ok {
		fmt.Println("có:", v)
	} else {
		fmt.Println("không có minh")
	}

	delete(soDu, "lan")
	for ten, tien := range soDu {
		fmt.Println(ten, tien)
	}
}
