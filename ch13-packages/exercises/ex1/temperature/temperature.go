// Package temperature は、温度の単位を変える
package temperature

// ToFahrenheit は、摂氏を華氏に変える
func ToFahrenheit(c float64) float64 {
	return c*9/5 + 32
}
