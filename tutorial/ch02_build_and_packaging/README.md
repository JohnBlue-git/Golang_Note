# Chapter 02 — Build and Packaging

Go separates the **module** (versioned dependency unit) from the **package**
(directory of source files compiled together). The tutorial's root
[`go.mod`](../go.mod) declares one module; this chapter demonstrates a
command package importing an `internal` package.

## C++ build concepts mapped to Go

| C++ / CMake | Go | Note |
|---|---|---|
| `CMakeLists.txt` / `project()` | `go.mod` | Declares the module path and Go language version; it is not a list of source files or build targets. |
| `add_executable()` / `add_library()` | `package main` / importable package | `go build` discovers `.go` files in a package directory. A directory is one package; distinct directories are distinct packages. |
| `target_link_libraries()` / package manager dependency | `require` entry in `go.mod` | `go get` updates module requirements; the module cache stores downloaded source. This tutorial's examples need no external dependency. |
| `PUBLIC` / `PRIVATE` declarations | uppercase / lowercase identifiers | Export is controlled by the first Unicode letter of each identifier, not by a per-member access section. |
| target-private source directory | `internal/` package | The Go compiler restricts imports of an `internal` package to the parent tree. |
| `cmake --build build` | `go build ./...` | Go compiles package directories and caches results. |
| CTest / unit-test target | `go test ./...` | Test files end in `_test.go`; tests live beside the package they test. |
| compiler/static-analysis checks | `go vet ./...` | Reports suspicious constructs; it complements compilation and tests. |

The example layout is:

```text
ch02_build_and_packaging/
├── cmd/hello/main.go              executable package
└── internal/greeting/greeting.go  module-internal package
```

See [`cmd/hello/main.go`](cmd/hello/main.go) and
[`internal/greeting/greeting.go`](internal/greeting/greeting.go). The greeting
package exports `Message` while keeping its normalization helper unexported.
[`greeting_test.go`](internal/greeting/greeting_test.go) tests the public API
from within its package.

## Module layout and workspaces

Go module import paths are rooted at the module path in `go.mod`, not at
relative filesystem paths. Go's `go.work` file can coordinate multiple
modules during local development; each module still has its own `go.mod`.
That differs from Cargo's workspace, where the workspace root lists member
crates and can own shared dependency/profile settings.

Run from the repository root:

```sh
./docker/run.sh run tutorial/ch02_build_and_packaging/cmd/hello
./docker/run.sh test tutorial
```

With Go installed locally, use `go run ./ch02_build_and_packaging/cmd/hello`
and `go test ./...` from the `tutorial/` module directory.
