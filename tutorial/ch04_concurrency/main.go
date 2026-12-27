package main

import (
	"context"
	"fmt"
	"slices"
)

func main() {
	values, err := parallelSquares(context.Background(), []int{1, 2, 3, 4, 5}, 3)
	if err != nil {
		fmt.Println("worker pool:", err)
		return
	}
	slices.Sort(values)
	fmt.Println("squares from worker pool:", values)

	var mutexCount MutexCounter
	var atomicCount AtomicCounter
	for i := 0; i < 100; i++ {
		mutexCount.Add(1)
		atomicCount.Add(1)
	}
	fmt.Printf("mutex count=%d, atomic count=%d\n", mutexCount.Value(), atomicCount.Value())

	cache := NewSafeMap()
	cache.Set("workers", 3)
	if count, ok := cache.Get("workers"); ok {
		fmt.Println("RWMutex-protected lookup:", count)
	}
}
