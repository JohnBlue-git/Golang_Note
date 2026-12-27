# Chapter 06 — Foreign Function Interface: C and C++

cgo allows Go code to call C and C++ through the platform's C ABI. The examples
compare matching implementations in [`native_c.c`](native_c.c) and
[`native_cpp.cpp`](native_cpp.cpp), declared in [`native.h`](native.h) and
called through Go wrappers in [`main.go`](main.go). They add integers with
overflow checks, pass a C-compatible struct by value, and measure a
NUL-terminated string's byte length. Tests include extreme signed coordinates
to verify both implementations widen before negating.

Unlike Rust's separate `c/` and `cpp/` source directories, these native files
sit beside the Go package: cgo compiles C and C++ files found in the package
directory, not recursively in subdirectories.

## C++ compared with Go/cgo

| C++ / C | Go | Note |
|---|---|---|
| C function declaration and linker symbol | `import "C"` plus `C.function(...)` | cgo parses the comment immediately before `import "C"` and generates wrappers. |
| `int32_t`, `int64_t`, C struct | `C.int32_t`, `C.int64_t`, generated `C.c_point` | Match the C ABI types and layout, not Go's platform-sized `int`. |
| `const char*` | `C.CString` / `C.GoString` | C strings are NUL-terminated and have explicit allocation/freeing rules. |
| C++ function | cgo call to a C-linkage wrapper | C++ code uses `extern "C"` linkage and C-compatible parameter/return types; cgo cannot call mangled C++ symbols directly. |
| C++ class or template API | no direct cgo equivalent | Export a narrow C ABI wrapper around C++ code; C++ name mangling, exceptions, and standard-library layouts are not a stable C ABI. |
| RAII / smart pointer | explicit C allocation ownership plus Go finalizers only when appropriate | Do not assume Go's GC frees C allocations or that a C library can retain a Go pointer. |

The C++ functions in `native_cpp.cpp` deliberately expose only a C ABI. They
do not expose C++ classes, templates, exceptions, or standard-library types
across the boundary. A C and C++ compiler must be available and `CGO_ENABLED`
must be enabled; the repository's Docker image includes both. `import "C"`
files also have platform and cross-compilation constraints that pure-Go
packages do not.

## Boundary rules

- Keep C calls behind small Go functions with Go-native inputs and results.
- Free C-allocated memory with the matching C allocator, such as `C.free`.
- Do not let C retain a pointer to Go memory after the call. Cgo's pointer
  rules and `runtime/cgo.Handle` exist for safe callback/state patterns.
- Validate sizes, ranges, and null pointers before converting them into
  assumptions in Go.
- Avoid crossing the boundary for tiny operations in hot loops; cgo calls
  have overhead.

Run from the repository root:

```sh
./docker/run.sh run tutorial/ch06_ffi
./docker/run.sh test tutorial ./ch06_ffi
```
