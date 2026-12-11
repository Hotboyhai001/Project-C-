// Bài 8: Viết test
// Chạy: go test -v ./bai08_test
package tinh

import "errors"

func RutTien(soDu, soTien int64) (int64, error) {
	if soTien > soDu {
		return 0, errors.New("không đủ tiền")
	}
	return soDu - soTien, nil
}
