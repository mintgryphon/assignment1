package shapes

import (
	"fmt"
	"math"
	"strings"
)

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct {
	Width  float64
	Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

type Square struct {
	Side float64
}

func (s Square) Area() float64 {
	return s.Side * s.Side
}

func (s Square) Perimeter() float64 {
	return 4 * s.Side
}

type Triangle struct {
	SideA float64
	SideB float64
	SideC float64
}

func (t Triangle) Area() float64 {
	p := (t.SideA + t.SideB + t.SideC) / 2
	return math.Sqrt(p * (p - t.SideA) * (p - t.SideB) * (p - t.SideC))
}

func (t Triangle) Perimeter() float64 {
	return t.SideA + t.SideB + t.SideC
}

func shapeName(s Shape) string {
	fullName := fmt.Sprintf("%T", s)
	if _, name, ok := strings.Cut(fullName, "."); ok {
		return name
	}
	return fullName
}

func PrintShapes() {
	list := []Shape{
		Rectangle{Width: 4, Height: 5},
		Circle{Radius: 3},
		Square{Side: 4},
		Triangle{SideA: 3, SideB: 4, SideC: 5},
	}

	fmt.Println("\nShapes")
	for _, s := range list {
		fmt.Printf("%s | Area: %.2f | Perimeter: %.2f\n", shapeName(s), s.Area(), s.Perimeter())
	}
}
