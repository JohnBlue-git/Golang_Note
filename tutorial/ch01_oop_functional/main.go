package main

import "fmt"

func main() {
	shapes := []Shape{
		Rectangle{Width: 3, Height: 4},
		Circle{Radius: 2},
		NamedShape{Name: "small rectangle", Shape: Rectangle{Width: 1, Height: 2}},
	}
	fmt.Println("areas:", areas(shapes))

	values := []int{1, 2, 3, 4, 5}
	squares := mapValues(values, func(value int) int { return value * value })
	evenSquares := filterValues(squares, func(value int) bool { return value%2 == 0 })
	fmt.Println("even squares:", evenSquares)
	fmt.Println("closure:", makeMultiplier(3)(7))

	var total Accumulator
	total.Add(4)
	total.Add(6)
	fmt.Println("accumulator:", total.Total())
}
