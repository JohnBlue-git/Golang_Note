# Chapter 04 — Concurrency

Go starts concurrent work with goroutines and coordinates it with channels,
`sync`, and `context`. This is not the same model as `async`/`await`: Go has no
language-level async function or explicit executor. The runtime schedules
goroutines over OS threads and integrates network I/O with its poller.

## C++ concurrency tools compared with Go

| C++ | Go | Note |
|---|---|---|
| `std::thread` / `std::jthread` | `go f()` | A goroutine is a lightweight runtime-managed task, not one OS thread per call. It has no automatic join handle; coordinate completion explicitly. |
| `std::thread::join` / `std::latch` | `sync.WaitGroup` | Add the expected task count before starting work; each task calls `Done`, and the caller blocks in `Wait`. |
| `std::mutex` + protected value | `sync.Mutex` | Lock around every access to shared mutable state. `defer mu.Unlock()` is a common way to pair lock/unlock. |
| `std::shared_ptr<T>` shared across threads | GC-managed pointer/reference types | Go manages memory lifetime, not concurrent safety. Protect mutable shared state with synchronization. |
| `std::shared_mutex` | `sync.RWMutex` | Many readers or one writer; prefer `Mutex` unless concurrent reads are useful. |
| `std::condition_variable` | `sync.Cond` | Always paired with a lock; wait in a loop and re-check the predicate after waking. |
| `std::atomic<T>` | `sync/atomic` typed values or functions | Use atomics for independent values, not as a substitute for a mutex protecting an invariant across several fields. |
| futures/promises / `std::async` | channels, goroutines, or callbacks | There is no standard `future<T>` or `co_await` syntax. A goroutine is started immediately; a channel can carry its result. |
| `std::stop_token` / cancellation flag | `context.Context` | Pass contexts explicitly for cancellation, deadlines, and request-scoped values. |
| bounded task pool | worker goroutines consuming a channel | Bound concurrency by starting a fixed number of workers and feeding jobs through a channel. |

## The worker-pool example

[`worker_pool.go`](worker_pool.go) starts a fixed number of workers, feeds
jobs through an unbuffered channel, and closes the result channel only after
all workers finish. `select` lets both the producer and workers stop when the
context is cancelled. The returned error reports cancellation instead of
silently treating partial output as complete.

Unbuffered channels synchronize a sender and receiver; buffered channels
provide a bounded queue. A channel has one clear owner for closing it: close a
channel when no more values will be sent, not when a receiver is finished.
Sending on or closing an already closed channel panics.

## Shared state and data races

[`shared_state.go`](shared_state.go) shows the two common synchronization
approaches: a mutex-protected counter and an atomic counter. Tests update both
from multiple goroutines. [`sync_primitives.go`](sync_primitives.go) adds a
condition-variable gate and an `RWMutex`-protected map; these examples show
the direct primitives even when channels make a better fit for a particular
message-passing design. Run the race detector with
`go test -race ./...` from `tutorial/`, or use `./docker/verify.sh` for the
standard compile/test/vet checks.

Go's standard library has no counting semaphore type. A buffered channel can
act as a simple token semaphore, while more advanced coordination may call
for `golang.org/x/sync/semaphore`.

Run the example and tests from the repository root:

```sh
./docker/run.sh run tutorial/ch04_concurrency
./docker/run.sh test tutorial ./ch04_concurrency
```
