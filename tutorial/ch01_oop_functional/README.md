# Chapter 01 — OOP and Functional Patterns

Go supports object-oriented design without classes or inheritance. State lives
in structs, methods are declared with receivers, and interfaces are satisfied
implicitly. Functions are first-class values, closures capture surrounding
variables, and type parameters support reusable transformations. The examples
are split between [`shapes.go`](shapes.go) and
[`functional.go`](functional.go); `main.go` runs them and
`patterns_test.go` tests the observable behavior.

## Structs, methods, interfaces, and composition

| C++ | Go | Note |
|---|---|---|
| `class Rectangle { double width; ... };` | `type Rectangle struct { Width float64 }` | A struct stores data. Go has no class declaration, constructors, or implicit `this`. |
| `double area() const` | `func (r Rectangle) Area() float64` | A method has a receiver. Value receivers get a copy; pointer receivers can mutate the original or avoid copying a large value. |
| abstract base class / pure virtual method | interface, e.g. `type Shape interface { Area() float64 }` | Types satisfy interfaces implicitly by implementing the methods; no `implements` declaration is needed. |
| virtual dispatch through a base pointer | interface value such as `Shape` | Method calls dispatch to the concrete value at run time. Keep interfaces small and define them near their consumers. |
| inheritance (`class Circle : Shape`) | composition and delegation | Go has no class inheritance. Embed a type for promoted fields/methods, or hold a field explicitly and delegate. Embedding is not subtype inheritance. |
| `public` / `private` members | uppercase / lowercase identifier names | Visibility is package-scoped. There are no per-field access labels. |

[`shapes.go`](shapes.go) defines `Rectangle` and `Circle` independently and
uses a `Shape` interface to calculate areas. `NamedShape` demonstrates
composition and delegation rather than an inheritance hierarchy.

Go does not require an object-oriented design. Prefer plain functions and
data types until methods or an interface improve the API. Unlike C++, an
interface is generally discovered from use: a package can accept a small
interface without requiring the implementation package to import it.

## Functions, closures, and transformations

| C++ | Go | Note |
|---|---|---|
| function pointer / `std::function` | function value, e.g. `func(int) int` | Functions can be passed and returned; a function value can be `nil`. |
| lambda with `[=]` or `[&]` | closure literal `func(x int) int { ... }` | Capture is implicit; the closure refers to the captured variable. |
| function template | generic function `mapValues[T, U any](...)` | Type arguments are inferred when possible. Go has constraints, but no C++ template specialization or operator overloading. |
| `std::transform` / `std::copy_if` | generic map/filter loops | The standard library offers generic slice helpers (`slices`), but not a built-in lazy iterator pipeline equivalent to C++ ranges. |
| `std::accumulate` | explicit loop or a generic fold helper | Go favors direct loops for many small transformations. |

[`functional.go`](functional.go) contains generic `mapValues` and
`filterValues` functions, plus a closure factory. These functions allocate a
new result slice; they do not mutate their input. Go does not enforce
immutability, so purity is a design choice rather than a type-system rule.

## Run and test

From the repository root:

```sh
./docker/run.sh run tutorial/ch01_oop_functional
./docker/run.sh test tutorial ./ch01_oop_functional
```

With Go installed locally, run `go run .` and `go test .` from this directory.
