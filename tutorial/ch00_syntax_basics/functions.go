package main

func apply(value int, transform func(int) int) int {
	return transform(value)
}

func makeAdder(amount int) func(int) int {
	return func(value int) int {
		return value + amount
	}
}
