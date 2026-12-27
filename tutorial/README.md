# Go Tutorial

A runnable, chapter-based introduction to Go. The sequence follows the
progression used by the companion Rust_Notes tutorial, adapted to Go's
language and standard library. Each chapter README compares C++ and Go,
links to the runnable source, and describes the important differences. The
examples use the Go standard library except for the C and C++ compilers needed
by cgo.

## Chapters

Read in order. Each chapter builds on the previous one.

| Chapter | Topics |
|---|---|
| [`ch00_syntax_basics`](ch00_syntax_basics/README.md) | Values and types, operators, control flow, functions/closures, errors, console/file I/O |
| [`ch01_oop_functional`](ch01_oop_functional/README.md) | Structs, methods, implicit interfaces, composition, closures, generics, map/filter |
| [`ch02_build_and_packaging`](ch02_build_and_packaging/README.md) | Modules, packages, exported identifiers, `internal`, dependencies, builds, tests, vet |
| [`ch03_stdlib_collections`](ch03_stdlib_collections/README.md) | Arrays, slice storage/capacity, maps, `range`, sorting, and generic helpers |
| [`ch04_concurrency`](ch04_concurrency/README.md) | Goroutines, channels, `select`, worker pools, mutexes, atomics, cancellation |
| [`ch05_networking`](ch05_networking/README.md) | TCP streams and IPC: subprocess pipes, Unix domain sockets, local TCP |
| [`ch06_ffi`](ch06_ffi/README.md) | Calling C and C++ with cgo, C types/layout, ownership, and the C ABI boundary |

## Run and verify

From the repository root, no host Go installation is needed:

```sh
./docker/run.sh run tutorial/ch00_syntax_basics
./docker/run.sh run tutorial/ch01_oop_functional
./docker/run.sh run tutorial/ch04_concurrency
./docker/run.sh test tutorial
./docker/verify.sh
```

The Docker image includes the C and C++ compilers needed by cgo. It runs Linux
containers, so the Unix-domain socket example is available; that example is
guarded by a Linux build tag.

With Go 1.21 or newer installed locally, you can instead run from this
directory:

```sh
go run ./ch00_syntax_basics
go run ./ch01_oop_functional
go run ./ch04_concurrency
go test ./...
go vet ./...
```

## IPC is not goroutine communication

Channels communicate between goroutines in one Go process. IPC communicates
between separate processes. This tutorial introduces OS pipes for child
processes and Unix domain sockets for local, bidirectional client/server
communication. TCP loopback is another IPC option; named pipes/FIFOs and
shared memory are additional, generally OS-specific choices.
