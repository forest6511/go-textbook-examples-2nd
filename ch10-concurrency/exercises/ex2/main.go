// #region def
package main

import (
	"fmt"
	"sync"
)

type Visits struct {
	mu     sync.Mutex
	counts map[string]int
}

func NewVisits() *Visits {
	return &Visits{counts: make(map[string]int)}
}

func (v *Visits) Add(page string) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.counts[page]++
}

func (v *Visits) Count(page string) int {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.counts[page]
}

// #endregion

// #region use
func main() {
	v := NewVisits()
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() { v.Add("/") })
	}
	wg.Wait()
	fmt.Println(v.Count("/"))
}

// #endregion
