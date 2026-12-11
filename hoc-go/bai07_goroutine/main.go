// Bài 7: Goroutine và Channel (chạy song song) — dùng trong store_test.go
// Chạy: go run ./bai07_goroutine
package main

import (
	"fmt"
	"time"
)

func chuyenTien(lan int, ketQua chan string) {
	time.Sleep(100 * time.Millisecond)        // giả vờ làm việc lâu
	ketQua <- fmt.Sprintf("xong lần %d", lan) // GỬI vào channel
}

func main() {
	// Goroutine: thêm chữ "go" trước lời gọi hàm => hàm chạy song song (như std::thread nhưng rất nhẹ)
	// Channel: "đường ống" để các goroutine gửi dữ liệu cho nhau an toàn
	ketQua := make(chan string)

	batDau := time.Now()
	for i := 1; i <= 5; i++ {
		go chuyenTien(i, ketQua)
	}

	for i := 0; i < 5; i++ {
		fmt.Println(<-ketQua) // NHẬN từ channel (đứng chờ nếu chưa có)
	}
	// 5 việc, mỗi việc 100ms, nhưng tổng chỉ ~100ms vì chạy song song
	fmt.Println("Tổng thời gian:", time.Since(batDau).Round(time.Millisecond))
}
