package util

import (
	"math/rand"
	"strings"
)

const alphabet = "abcdefghijklmnopqrstuvwxyz"

// RandomInt trả về số ngẫu nhiên trong [min, max]
func RandomInt(min, max int64) int64 {
	return min + rand.Int63n(max-min+1)
}

// RandomString trả về chuỗi ngẫu nhiên dài n ký tự
func RandomString(n int) string {
	var sb strings.Builder
	for i := 0; i < n; i++ {
		sb.WriteByte(alphabet[rand.Intn(len(alphabet))])
	}
	return sb.String()
}

func RandomOwner() string  { return RandomString(6) }
func RandomMoney() int64   { return RandomInt(0, 1000) }
func RandomCurrency() string {
	currencies := []string{"USD", "EUR", "VND"}
	return currencies[rand.Intn(len(currencies))]
}
