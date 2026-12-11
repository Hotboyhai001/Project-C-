package tinh

import "testing"

// File test phải tên ..._test.go, hàm test phải tên TestXxx(t *testing.T)
func TestRutTienThanhCong(t *testing.T) {
	soDu, err := RutTien(100, 30)
	if err != nil {
		t.Fatal("không mong đợi lỗi:", err)
	}
	if soDu != 70 {
		t.Errorf("mong đợi 70, nhận được %d", soDu)
	}
}

func TestRutTienKhongDu(t *testing.T) {
	_, err := RutTien(100, 300)
	if err == nil {
		t.Error("mong đợi có lỗi nhưng không có")
	}
	// Simple Bank dùng thư viện testify cho gọn: require.NoError(t, err), require.Equal(t, 70, soDu)
}
