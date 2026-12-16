package shapes

import (
	"fmt"
	"math"
)

// S1
type Shape interface {
	Area() float64
	Perimeter() float64
	Name() string
}

func (r Rectangle) Name() string { return "Rectangle" }
func (r Triangle) Name() string  { return "Triangle" }
func (r Circle) Name() string    { return "Circle" }
func (r Square) Name() string    { return "Square" }

// S2
type Rectangle struct {
	w float64
	h float64
}
type Triangle struct {
	sideA float64
	sideB float64
	sideC float64
}
type Circle struct {
	r float64
}
type Square struct {
	s float64
}

func (r Rectangle) Area() float64 {
	return r.h * r.w
}
func (r Rectangle) Perimeter() float64 {
	return 2 * (r.h + r.w)
}

func (t Triangle) Area() float64 {
	p := (t.sideA + t.sideB + t.sideC) / 2
	return math.Sqrt(p * (p - t.sideA) * (p - t.sideB) * (p - t.sideC))
}
func (t Triangle) Perimeter() float64 {
	return t.sideA + t.sideB + t.sideC
}

func (c Circle) Area() float64 {
	return math.Pi * c.r * c.r
}
func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.r
}

func (s Square) Area() float64 {
	return s.s * s.s
}
func (s Square) Perimeter() float64 {
	return 4 * s.s
}

// S3
func PrintShapes() {
	list := []Shape{Rectangle{4, 5}, Triangle{3, 4, 5}, Circle{4}, Square{6}}
	for _, s := range list {
		fmt.Printf("%-10s | area: %.2f | perimeter: %.2f\n", s.Name(), s.Area(), s.Perimeter())
	}
}
