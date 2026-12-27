# Chapter 00 — Syntax Basics

This is the foundation for the rest of the tutorial. Read the examples in
`types.go`, `control_flow.go`, `functions.go`, and `errors_io.go`; `main.go`
ties the topics together, and `syntax_test.go` checks error and file behavior.
Go has garbage collection and pointers, but no C++-style deterministic
destructor or Rust-style ownership/borrow checker.

## Variables, types, operators, and strings

| C++ | Go | Note |
|---|---|---|
| `int x = 5;` | `x := 5` | A short declaration creates a mutable local. |
| `const int limit = 10;` | `const limit = 10` | Go constants are compile-time values with restricted types; `const` does not make a struct or slice immutable. |
| `std::int32_t`, `std::uint64_t` | `int32`, `uint64` | Fixed-width types are explicit; `int` is platform-sized. |
| `char` / `std::string` | `byte` / `string` | Go strings are immutable byte sequences (commonly UTF-8); `rune` represents a Unicode code point. `len(s)` counts bytes, not runes. |
| arithmetic and comparisons | same familiar operators | Go has no operator overloading; `&&` and `||` short-circuit. |
| raw pointer/reference | `*T` / `&value` | Pointers can refer to values, but Go has no pointer arithmetic and its GC controls object reclamation. |

See [`types.go`](types.go). Go has no C++ `static` local/member variable
feature. Package-level variables persist for the process lifetime; use
`sync.Once` or `sync.OnceValue` when initialization must happen once at run
time rather than during package initialization.

## Values, pointers, and memory

| C++ | Go | Note |
|---|---|---|
| pass-by-value | pass-by-value | Structs and arrays are copied; slices, maps, channels, and interfaces are small descriptors/handles that can refer to shared data. |
| `T&` / `T*` | `*T` | Go has pointers but no reference type, pointer arithmetic, or ownership annotations. A pointer parameter lets a function mutate the caller's value. |
| `std::unique_ptr<T>` / RAII | no direct equivalent | The garbage collector reclaims reachable heap objects. It does not close files or sockets; use `defer` for deterministic cleanup. |
| dangling reference / use-after-free | generally prevented by GC reachability | Go has no Rust-style borrow checker or lifetime parameters. Logical races and resource leaks are still possible. |

## Control flow

| C++ | Go | Note |
|---|---|---|
| `if` / `else` | `if` / `else` | Conditions do not require parentheses; braces are mandatory. |
| `switch (x)` | `switch x` | A case does not fall through unless `fallthrough` is written. A switch can also omit its expression and test conditions. |
| `for (init; cond; post)` / `while` | `for init; cond; post` / `for cond` | `for` is Go's only loop keyword. |
| range-based `for` | `for index, value := range items` | `range` is also available for arrays, maps, strings, and channels. |

See [`control_flow.go`](control_flow.go).

## Functions and closures

Functions are values and can be passed to, or returned from, other functions.
The closure returned by `makeAdder` captures `amount`; Go captures variables
by reference to the captured variable, not with a C++ capture list. Functions
can return multiple values, commonly `(T, error)`.

| C++ | Go | Note |
|---|---|---|
| free function | `func name(...) ...` | Functions can return multiple results. |
| lambda `[](int x) { ... }` | `func(x int) int { ... }` | Captures are implicit; there is no `[=]`/`[&]` capture list. |
| `std::function<R(Args...)>` | function type `func(Args) R` | Function values are nilable and are not comparable except to `nil`. |

See [`functions.go`](functions.go); generics and reusable functional
transformations continue in [Chapter 01](../ch01_oop_functional/README.md).
Go has no textual macro/preprocessor system comparable to C++ `#define`;
build constraints and `go:generate` solve narrower configuration and
code-generation tasks.

## Errors and I/O

Go represents ordinary failures as `error` values. Callers check and return
them explicitly; `%w`, `errors.Is`, and `errors.As` preserve error identity
through context. A panic is for an unrecoverable programming failure, not a
replacement for C++ exceptions in normal control flow.

| C++ | Go | Note |
|---|---|---|
| `throw` / `try` / `catch` | `return value, err` | Errors are ordinary values, not stack unwinding. |
| `std::ifstream` / `std::ofstream` | `os.ReadFile` / `os.WriteFile` | Small-file helpers return errors; `os.Open` plus `io.Reader`/`io.Writer` supports streaming. |
| RAII or a scope guard | `defer file.Close()` | `defer` runs when the surrounding function returns; check errors from operations and close when they matter. |
| `std::cout` / `std::cin` | `fmt.Print` / `fmt.Fscan` | Formatting and scanning are in the standard library. |

[`errors_io.go`](errors_io.go) wraps parse and filesystem failures with
`%w`; tests prove errors remain inspectable and the file round trip succeeds.

## Run

From the repository root, run
`./docker/run.sh run tutorial/ch00_syntax_basics`. With Go installed locally,
run `go run .` here. Test the chapter with
`./docker/run.sh test tutorial ./ch00_syntax_basics`.
