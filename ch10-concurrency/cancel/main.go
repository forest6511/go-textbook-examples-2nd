// #region def
package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func work(ctx context.Context, name string) string {
	select {
	case <-time.After(5 * time.Second):
		return name + ": 完了"
	case <-ctx.Done():
		return name + ": " + ctx.Err().Error()
	}
}

// #endregion

// #region use
func main() {
	parent, cancel := context.WithCancel(context.Background())
	defer cancel()
	child, cancelChild := context.WithTimeout(parent, time.Minute)
	defer cancelChild()

	results := make([]string, 2)
	var wg sync.WaitGroup
	wg.Go(func() { results[0] = work(parent, "親") })
	wg.Go(func() { results[1] = work(child, "子") })

	cancel()
	wg.Wait()
	fmt.Println(results[0])
	fmt.Println(results[1])
}

// #endregion
