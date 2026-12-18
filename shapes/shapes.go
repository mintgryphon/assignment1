package shapes

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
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

func readFloat(reader *bufio.Reader, prompt string) float64 {
	for {
		fmt.Print(prompt)
		line, err := reader.ReadString('\n')
		if err != nil {
			return 0
		}
		val, err := strconv.ParseFloat(strings.TrimSpace(line), 64)
		if err != nil || math.IsNaN(val) || math.IsInf(val, 0) {
			fmt.Println("Invalid number, try again.")
			continue
		}
		return val
	}
}

func PrintShapes() {
	reader := bufio.NewReader(os.Stdin)

	rectWidth := readFloat(reader, "Rectangle width: ")
	rectHeight := readFloat(reader, "Rectangle height: ")
	circleRadius := readFloat(reader, "Circle radius: ")
	squareSide := readFloat(reader, "Square side: ")
	triA := readFloat(reader, "Triangle side A: ")
	triB := readFloat(reader, "Triangle side B: ")
	triC := readFloat(reader, "Triangle side C: ")

	list := []Shape{
		Rectangle{Width: rectWidth, Height: rectHeight},
		Circle{Radius: circleRadius},
		Square{Side: squareSide},
		Triangle{SideA: triA, SideB: triB, SideC: triC},
	}

	fmt.Println("\nShapes")
	for _, s := range list {
		fmt.Printf("%s | Area: %.2f | Perimeter: %.2f\n", shapeName(s), s.Area(), s.Perimeter())
	}
}
