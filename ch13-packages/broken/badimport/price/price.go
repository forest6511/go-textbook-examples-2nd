// Package price は、税込みの価格を計算する
package price

const taxPercent = 10

// WithTax は、税込みの価格を返す
func WithTax(yen int) int {
	return yen + yen*taxPercent/100
}
