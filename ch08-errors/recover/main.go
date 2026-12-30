package main

import "fmt"

func runJob(name string, job func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%s が止まりました: %v", name, r)
		}
	}()
	job()
	return nil
}

func main() {
	nums := []int{1, 2, 3}
	i := 5

	fmt.Println(runJob("集計", func() { fmt.Println(nums[i]) }))
	fmt.Println(runJob("表示", func() { fmt.Println(nums[0]) }))
}
