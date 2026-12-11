// Bài 1: Chương trình đầu tiên
// Chạy: go run ./bai01_hello
//
// C++:  #include <iostream>
//
//	int main() { std::cout << "Xin chao" << std::endl; }
package main // mỗi file thuộc 1 package; "main" = chương trình chạy được

import "fmt" // giống #include, "fmt" dùng để in ra màn hình

func main() { // hàm main, KHÔNG có kiểu trả về, KHÔNG có return 0
	fmt.Println("Xin chao Go!")             // như cout << ... << endl
	fmt.Printf("%d + %d = %d\n", 2, 3, 2+3) // như printf của C
	// Lưu ý: KHÔNG cần dấu ; cuối dòng
	// Lưu ý: dấu { PHẢI nằm cùng dòng với func/if/for
}
