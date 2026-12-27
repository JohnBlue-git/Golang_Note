package main

import (
	"math"
	"reflect"
	"testing"
)

func TestShapeInterfaceAndComposition(t *testing.T) {
	shapes := []Shape{
		Rectangle{Width: 3, Height: 4},
		Circle{Radius: 1},
		NamedShape{Name: "delegated", Shape: Rectangle{Width: 2, Height: 5}},
	}
	got := areas(shapes)
	if got[0] != 12 || math.Abs(got[1]-math.Pi) > 1e-12 || got[2] != 10 {
		t.Fatalf("areas() = %v, unexpected shape areas", got)
	}
}

func TestFunctionalTransformationsDoNotMutateInput(t *testing.T) {
	values := []int{1, 2, 3, 4}
	squares := mapValues(values, func(value int) int { return value * value })
	evens := filterValues(squares, func(value int) bool { return value%2 == 0 })

	if !reflect.DeepEqual(evens, []int{4, 16}) {
		t.Fatalf("filtered squares = %v, want [4 16]", evens)
	}
	if !reflect.DeepEqual(values, []int{1, 2, 3, 4}) {
		t.Fatalf("input changed: %v", values)
	}
	if got := makeMultiplier(3)(7); got != 21 {
		t.Fatalf("closure result = %d, want 21", got)
	}
}

func TestAccumulatorPointerReceiver(t *testing.T) {
	var total Accumulator
	total.Add(2)
	total.Add(5)
	if got := total.Total(); got != 7 {
		t.Fatalf("Total() = %d, want 7", got)
	}
}
