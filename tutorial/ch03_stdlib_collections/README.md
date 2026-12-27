# Chapter 03 — Standard Library Collections

Go's core collections are arrays, slices, and maps. This chapter also
demonstrates iteration, sorting, and a generic map helper; generic
transformations were introduced in
[Chapter 01](../ch01_oop_functional/README.md).

## C++ STL compared with Go

| C++ | Go | Note |
|---|---|---|
| `std::array<T, N>` | `[N]T` | The length is part of the array type, and assigning an array copies its elements. |
| `std::vector<T>` | `[]T` | A slice is a descriptor over an underlying array: pointer, length, and capacity. `append` may reuse that array or allocate a new one. |
| `std::string` | `string` | Go strings are immutable byte sequences; convert to `[]byte` when you need mutable bytes. |
| `std::unordered_map<K, V>` | `map[K]V` | Hash map with unspecified iteration order. Concurrent writes require synchronization. |
| `std::map<K, V>` | no built-in ordered map | Sort keys or use a third-party tree implementation when ordered lookup is required. |
| `std::set<T>` / `std::unordered_set<T>` | no built-in set | A `map[T]struct{}` is a common set representation. |
| `std::deque<T>` | no direct built-in equivalent | Slices are usually enough; a ring buffer or deque requires a custom type or dependency. |
| `<algorithm>` / C++20 ranges | `for range`, `slices`, `maps` | Go favors explicit loops and eager helpers; there is no built-in lazy range pipeline. |

## Slice semantics: the important difference from `std::vector`

A slice assignment copies only its descriptor, not its elements. Two slices
can therefore refer to the same backing array. Appending can change whether
they continue to share storage, depending on capacity. [`collections.go`](collections.go)
uses `slices.Clone` in `appendCopy` when an independent result is required.

Use `len` and `cap` to inspect slices. A nil slice is valid and has length
zero; appending to it works. A nil map can be read, but assigning to it
panics, so initialize maps with `make` or a map literal before writing.

## Traversal, ordering, and lookups

`for index, value := range values` traverses a collection. `range` over a map
does not promise a stable order. A map lookup can return `(value, ok)` to
distinguish a missing key from a stored zero value. `slices.Sort` sorts ordered
slice element types; this chapter sorts map keys when deterministic output is
needed.

See [`main.go`](main.go), [`collections.go`](collections.go), and the tests
in [`collections_test.go`](collections_test.go).

Run from the repository root:

```sh
./docker/run.sh run tutorial/ch03_stdlib_collections
./docker/run.sh test tutorial ./ch03_stdlib_collections
```
