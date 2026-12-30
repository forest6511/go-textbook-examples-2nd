// #region def
package main

import (
	"fmt"
	"sync"
)

type Counter struct {
	mu sync.Mutex
	n  int
}

func (c *Counter) Add() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n++
}

func (c *Counter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}

// #endregion

// #region use
func main() {
	var c Counter
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			for range 10000 {
				c.Add()
			}
		})
	}
	wg.Wait()
	fmt.Println(c.Value())
}

// #endregion
