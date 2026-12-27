package main

import "sync"

type ReadyGate struct {
	mu    sync.Mutex
	cond  *sync.Cond
	ready bool
}

func NewReadyGate() *ReadyGate {
	gate := &ReadyGate{}
	gate.cond = sync.NewCond(&gate.mu)
	return gate
}

func (g *ReadyGate) Wait() {
	g.mu.Lock()
	defer g.mu.Unlock()
	for !g.ready {
		g.cond.Wait()
	}
}

func (g *ReadyGate) Open() {
	g.mu.Lock()
	g.ready = true
	g.cond.Broadcast()
	g.mu.Unlock()
}

type SafeMap struct {
	mu     sync.RWMutex
	values map[string]int
}

func NewSafeMap() *SafeMap {
	return &SafeMap{values: make(map[string]int)}
}

func (m *SafeMap) Set(key string, value int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.values[key] = value
}

func (m *SafeMap) Get(key string) (int, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	value, ok := m.values[key]
	return value, ok
}
