// #region list
package main

import "fmt"

type List[T any] struct {
	items []T
}

func (l List[T]) Where(keep func(T) bool) List[T] {
	var result List[T]
	for _, v := range l.items {
		if keep(v) {
			result.items = append(result.items, v)
		}
	}
	return result
}

// #endregion

// #region map
// Map は、T とは別の型 U の List を返す
func (l List[T]) Map[U any](convert func(T) U) List[U] {
	var result List[U]
	for _, v := range l.items {
		result.items = append(result.items, convert(v))
	}
	return result
}

// #endregion

// #region use
func main() {
	prices := List[int]{items: []int{300, 980, 1200}}

	labels := prices.
		Where(func(p int) bool { return p >= 500 }).
		Map(func(p int) string { return fmt.Sprintf("%d円", p) })
	fmt.Println(labels.items)
}

// #endregion
