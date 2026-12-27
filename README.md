# Golang Notes

This repository contains runnable Go examples and a chapter-based tutorial
that follows the same learning progression as the companion Rust_Notes
tutorial. Each Go chapter includes C++ comparison tables, linked source, and
tests for behavior the chapter introduces.

## Sections

- [Docker toolchain and commands](./docker/README.md)
- [Go tutorial](./tutorial/README.md)
- [Go playground](./playground/README.md)
- [OOP and package design](./oop/README.md)
- [Concurrency and asynchronous patterns](./concurrency/README.md)
- [Goroutine tutorial](./concurrency/goroutines-tutorial/README.md)

## Quick Start

Docker is the easiest way to run everything; Go does not need to be installed
on the host. The first run downloads the Go toolchain image.

```sh
./docker/run.sh
./docker/run.sh run tutorial/ch00_syntax_basics
./docker/verify.sh
```

The standalone [playground](./playground/README.md) runs by default. Docker
commands and native Go alternatives are documented in
[docker/README.md](./docker/README.md).

Go 1.21 or newer can also be installed and used directly; Docker is optional.

## Scope

The tutorial chapters are intended to be read in order:

1. `ch00_syntax_basics/`: values, control flow, functions, errors, and I/O
2. `ch01_oop_functional/`: structs, methods, interfaces, composition, and
   functional patterns
3. `ch02_build_and_packaging/`: modules, packages, visibility, dependencies,
   build, test, and vet
4. `ch03_stdlib_collections/`: arrays, slices, maps, and collection operations
5. `ch04_concurrency/`: goroutines, channels, synchronization, and cancellation
6. `ch05_networking/`: TCP plus inter-process communication (IPC)
7. `ch06_ffi/`: calling C and C++ through cgo

The existing examples remain available in their own modules:

- `oop/`: structs, interfaces, methods, packages, and package layout
- `concurrency/`: goroutines, channels, worker pools, pipelines, mutexes,
  wait groups, and `select`
- `goroutines-tutorial/`: beginner to advanced standalone examples

