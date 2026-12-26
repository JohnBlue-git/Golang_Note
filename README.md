# Golang Notes

This repository contains focused, runnable examples for Go object-oriented
patterns and concurrent programming.

## Sections

- [OOP and package design](./oop/README.md)
- [Concurrency and asynchronous patterns](./concurrency/README.md)
- [Goroutine tutorial](./concurrency/goroutines-tutorial/README.md)

## Quick Start

Go 1.21 or newer is required.

```sh
cd oop
go run .

cd ../concurrency
go run .

cd goroutines-tutorial/01-basic
go run .
```

## Validation

```sh
(cd oop && go test ./... && go vet ./...)
(cd concurrency && go test ./... && go vet ./...)
for example in concurrency/goroutines-tutorial/*; do
  (cd "$example" && go run .)
done
```

## Scope

The repository separates examples into modules:

- `oop/`: structs, interfaces, methods, packages, and package layout
- `concurrency/`: goroutines, channels, worker pools, pipelines, mutexes,
  wait groups, and `select`
- `goroutines-tutorial/`: beginner to advanced standalone examples

