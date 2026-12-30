package shipping

import "errors"

var ErrNegative = errors.New("合計は0以上にしてください")

// Fee は送料を返す。合計が5000円以上なら無料
func Fee(total int) (int, error) {
	if total < 0 {
		return 0, ErrNegative
	}
	if total >= 5000 {
		return 0, nil
	}
	return 500, nil
}
