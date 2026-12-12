package shapes

import (
	"fmt"
	"math"
)

// Shape defines geometric shapes that can compute their area and perimeter.
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Rectangle represents a rectangle with a width and height.
type Rectangle struct {
	Width  float64
	Height float64
}

// Area returns the area of the rectangle.
func (r Rectangle) Area() float64 {
	if r.Width <= 0 || r.Height <= 0 {
		return 0
	}
	return r.Width * r.Height
}

// Perimeter returns the perimeter of the rectangle.
func (r Rectangle) Perimeter() float64 {
	if r.Width <= 0 || r.Height <= 0 {
		return 0
	}
	return 2 * (r.Width + r.Height)
}

// Circle represents a circle with a given radius.
type Circle struct {
	Radius float64
}

// Area returns the area of the circle.
func (c Circle) Area() float64 {
	if c.Radius <= 0 {
		return 0
	}
	return math.Pi * c.Radius * c.Radius
}

// Perimeter returns the circumference of the circle.
func (c Circle) Perimeter() float64 {
	if c.Radius <= 0 {
		return 0
	}
	return 2 * math.Pi * c.Radius
}

// Square represents a square with equal sides.
type Square struct {
	Side float64
}

// Area returns the area of the square.
func (s Square) Area() float64 {
	if s.Side <= 0 {
		return 0
	}
	return s.Side * s.Side
}

// Perimeter returns the perimeter of the square.
func (s Square) Perimeter() float64 {
	if s.Side <= 0 {
		return 0
	}
	return 4 * s.Side
}

// Triangle represents a triangle defined by the lengths of its three sides.
type Triangle struct {
	SideA float64
	SideB float64
	SideC float64
}

// IsValid reports whether the three side lengths form a valid triangle.
func (t Triangle) IsValid() bool {
	if t.SideA <= 0 || t.SideB <= 0 || t.SideC <= 0 {
		return false
	}
	return t.SideA+t.SideB > t.SideC &&
		t.SideA+t.SideC > t.SideB &&
		t.SideB+t.SideC > t.SideA
}

// Area computes the area of the triangle using Heron's formula.
func (t Triangle) Area() float64 {
	if !t.IsValid() {
		return 0
	}
	s := t.Perimeter() / 2
	return math.Sqrt(s * (s - t.SideA) * (s - t.SideB) * (s - t.SideC))
}

// Perimeter returns the sum of the triangle's three sides.
func (t Triangle) Perimeter() float64 {
	if !t.IsValid() {
		return 0
	}
	return t.SideA + t.SideB + t.SideC
}

// ShapeType returns a readable name for a Shape value.
func ShapeType(s Shape) string {
	switch s.(type) {
	case Rectangle, *Rectangle:
		return "Rectangle"
	case Circle, *Circle:
		return "Circle"
	case Square, *Square:
		return "Square"
	case Triangle, *Triangle:
		return "Triangle"
	default:
		return fmt.Sprintf("%T", s)
	}
}

// PrintShapes prints the type, area, and perimeter of each shape with 2 decimal places.
func PrintShapes(shapeList []Shape) {
	if len(shapeList) == 0 {
		fmt.Println("No shapes to display.")
		return
	}

	fmt.Println("\n--- Shapes Summary ---")
	for _, s := range shapeList {
		if s == nil {
			continue
		}
		fmt.Printf("%-10s | Area: %8.2f | Perimeter: %8.2f\n",
			ShapeType(s), s.Area(), s.Perimeter())
	}
}

// RunDemo creates sample shapes in a []Shape slice and displays their measurements.
func RunDemo() {
	shapeList := []Shape{
		Rectangle{Width: 5, Height: 3},
		Circle{Radius: 4},
		Square{Side: 6},
		Triangle{SideA: 3, SideB: 4, SideC: 5},
	}

	PrintShapes(shapeList)
}
