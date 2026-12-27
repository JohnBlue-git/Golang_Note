package main

import (
	"math"
	"testing"
)

func TestCAndCppFunctions(t *testing.T) {
	if got, err := addThroughC(20, 22); err != nil || got != 42 {
		t.Fatalf("addThroughC() = (%d, %v), want (42, nil)", got, err)
	}
	if got, err := addThroughCpp(20, 22); err != nil || got != 42 {
		t.Fatalf("addThroughCpp() = (%d, %v), want (42, nil)", got, err)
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

func TestCAndCppAdditionRejectOverflow(t *testing.T) {
	for _, add := range []struct {
		name string
		fn   func(int64, int64) (int64, error)
	}{
		{name: "C", fn: addThroughC},
		{name: "C++", fn: addThroughCpp},
	} {
		t.Run(add.name, func(t *testing.T) {
			for _, value := range []int64{math.MaxInt64, math.MinInt64} {
				if got, err := add.fn(value, 0); err != nil || got != value {
					t.Errorf("addition(%d, 0) = (%d, %v), want (%d, nil)", value, got, err, value)
				}
			}
			for _, inputs := range [][2]int64{
				{math.MaxInt64, 1},
				{math.MinInt64, -1},
			} {
				if got, err := add.fn(inputs[0], inputs[1]); err == nil {
					t.Errorf("addition(%d, %d) = %d, want overflow error", inputs[0], inputs[1], got)
				}
			}
		})
	}
}
