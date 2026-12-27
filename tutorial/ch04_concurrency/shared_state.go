package main

import (
	"sync"
	"sync/atomic"
)

type MutexCounter struct {
	mu    sync.Mutex
	value int64
}

func (c *MutexCounter) Add(delta int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.value += delta
}

func (c *MutexCounter) Value() int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.value
}

type AtomicCounter struct {
	value atomic.Int64
}

func (c *AtomicCounter) Add(delta int64) {
	c.value.Add(delta)
}

func (c *AtomicCounter) Value() int64 {
	return c.value.Load()
}
