package shipping

// Fee は送料を返す。合計が5000円以上なら無料
func Fee(total int) int {
	if total >= 5000 {
		return 0
	}
	return 500
}
