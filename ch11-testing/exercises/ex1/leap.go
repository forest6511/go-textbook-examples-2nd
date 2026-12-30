package leap

// IsLeap は、うるう年なら true を返す
func IsLeap(year int) bool {
	return year%4 == 0 && (year%100 != 0 || year%400 == 0)
}
