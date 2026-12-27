package main

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"sync"
	"testing"
	"time"
)

func TestParallelSquares(t *testing.T) {
	got, err := parallelSquares(context.Background(), []int{1, 2, 3, 4}, 2)
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(got)
	if !reflect.DeepEqual(got, []int{1, 4, 9, 16}) {
		t.Fatalf("parallelSquares() = %v, want squares [1 4 9 16]", got)
	}
}

func TestParallelSquaresRejectsInvalidWorkerCount(t *testing.T) {
	if _, err := parallelSquares(context.Background(), []int{1}, 0); err == nil {
		t.Fatal("parallelSquares accepted zero workers")
	}
}

func TestParallelSquaresReportsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := parallelSquares(ctx, []int{1, 2, 3}, 2); !errors.Is(err, context.Canceled) {
		t.Fatalf("parallelSquares() error = %v, want context.Canceled", err)
	}
}

func TestCountersAreSafeForConcurrentUpdates(t *testing.T) {
	const goroutines = 8
	const increments = 100
	var mutexCounter MutexCounter
	var atomicCounter AtomicCounter
	var wg sync.WaitGroup

	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			for i := 0; i < increments; i++ {
				mutexCounter.Add(1)
				atomicCounter.Add(1)
			}
		}()
	}
	wg.Wait()

	want := int64(goroutines * increments)
	if got := mutexCounter.Value(); got != want {
		t.Fatalf("mutex counter = %d, want %d", got, want)
	}
	if got := atomicCounter.Value(); got != want {
		t.Fatalf("atomic counter = %d, want %d", got, want)
	}
}

func TestReadyGateReleasesAllWaiters(t *testing.T) {
	const waiterCount = 3
	gate := NewReadyGate()
	released := make(chan struct{}, waiterCount)
	for i := 0; i < waiterCount; i++ {
		go func() {
			gate.Wait()
			released <- struct{}{}
		}()
	}

	gate.Open()
	for i := 0; i < waiterCount; i++ {
		select {
		case <-released:
		case <-time.After(time.Second):
			t.Fatal("gate did not release every waiter")
		}
	}
}

func TestSafeMapSupportsConcurrentAccess(t *testing.T) {
	const writers = 8
	values := NewSafeMap()
	var wg sync.WaitGroup

	wg.Add(writers)
	for i := 0; i < writers; i++ {
		go func(value int) {
			defer wg.Done()
			values.Set("shared", value)
			_, _ = values.Get("shared")
		}(i)
	}
	wg.Wait()
	if _, ok := values.Get("shared"); !ok {
		t.Fatal("concurrent writes left the key absent")
	}
}
