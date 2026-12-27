package main

type Shape interface {
	Area() float64
}

type Rectangle struct {
	Width  float64
	Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return 3.141592653589793 * c.Radius * c.Radius
}

type NamedShape struct {
	Name  string
	Shape Shape
}

func (n NamedShape) Area() float64 {
	return n.Shape.Area()
}

type Accumulator struct {
	total int
}

func (a *Accumulator) Add(value int) {
	a.total += value
}

func (a Accumulator) Total() int {
	return a.total
}

func areas(shapes []Shape) []float64 {
	result := make([]float64, 0, len(shapes))
	for _, shape := range shapes {
		result = append(result, shape.Area())
	}
	return result
}
