package main

import (
	"context"
	"fmt"
	"sync"
)

func parallelSquares(ctx context.Context, inputs []int, workerCount int) ([]int, error) {
	if workerCount < 1 {
		return nil, fmt.Errorf("worker count must be positive, got %d", workerCount)
	}

	jobs := make(chan int)
	results := make(chan int)
	var workers sync.WaitGroup

	worker := func() {
		defer workers.Done()
		for {
			select {
			case <-ctx.Done():
				return
			case value, ok := <-jobs:
				if !ok {
					return
				}
				select {
				case results <- value * value:
				case <-ctx.Done():
					return
				}
			}
		}
	}

	workers.Add(workerCount)
	for i := 0; i < workerCount; i++ {
		go worker()
	}

	go func() {
		defer close(jobs)
		for _, value := range inputs {
			select {
			case jobs <- value:
			case <-ctx.Done():
				return
			}
		}
	}()

	go func() {
		workers.Wait()
		close(results)
	}()

	squares := make([]int, 0, len(inputs))
	for square := range results {
		squares = append(squares, square)
	}
	if err := ctx.Err(); err != nil {
		return squares, err
	}
	return squares, nil
}
