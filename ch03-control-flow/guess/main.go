// #region read
package main

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
)

func main() {
	answer := rand.IntN(100) + 1 // 1から100までの数
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("1から100までの数を当ててください")
	for scanner.Scan() { // 1行ずつ読む
		n, err := strconv.Atoi(scanner.Text())
		if err != nil {
			fmt.Println("数字を入力してください")
			continue
		}
		// #endregion

		// #region judge
		switch {
		case n < answer:
			fmt.Println("もっと大きい")
		case n > answer:
			fmt.Println("もっと小さい")
		default:
			fmt.Println("正解です")
			return
		}
	}
}

// #endregion
