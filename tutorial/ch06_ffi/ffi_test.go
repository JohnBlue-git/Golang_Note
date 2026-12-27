package main

import (
	"math"
	"testing"
)

func TestCAndCppFunctions(t *testing.T) {
	if got := addThroughC(20, 22); got != 42 {
		t.Fatalf("addThroughC() = %d, want 42", got)
	}
	if got := addThroughCpp(20, 22); got != 42 {
		t.Fatalf("addThroughCpp() = %d, want 42", got)
	}
	if got := manhattanThroughC(-3, 4); got != 7 {
		t.Fatalf("manhattanThroughC() = %d, want 7", got)
	}
	if got := manhattanThroughCpp(-3, 4); got != 7 {
		t.Fatalf("manhattanThroughCpp() = %d, want 7", got)
	}
	if got := manhattanThroughC(math.MinInt32, math.MaxInt32); got != 4294967295 {
		t.Fatalf("extreme Manhattan distance = %d", got)
	}
	if got := manhattanThroughCpp(math.MinInt32, math.MaxInt32); got != 4294967295 {
		t.Fatalf("extreme C++ Manhattan distance = %d", got)
	}
	if got := cStringByteLength("Go界"); got != 5 {
		t.Fatalf("C string byte length = %d, want 5", got)
	}
	if got := cppStringByteLength("Go界"); got != 5 {
		t.Fatalf("C++ string byte length = %d, want 5", got)
	}
}
