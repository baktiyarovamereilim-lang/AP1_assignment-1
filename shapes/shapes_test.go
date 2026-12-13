package shapes

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-6
}

func TestShapesCalculations(t *testing.T) {
	rect := Rectangle{Width: 5, Height: 3}
	if !almostEqual(rect.Area(), 15) || !almostEqual(rect.Perimeter(), 16) {
		t.Errorf("Rectangle got area=%.2f perimeter=%.2f", rect.Area(), rect.Perimeter())
	}

	circle := Circle{Radius: 4}
	expectedCircleArea := math.Pi * 16
	expectedCirclePerim := 2 * math.Pi * 4
	if !almostEqual(circle.Area(), expectedCircleArea) || !almostEqual(circle.Perimeter(), expectedCirclePerim) {
		t.Errorf("Circle got area=%.4f perimeter=%.4f", circle.Area(), circle.Perimeter())
	}

	square := Square{Side: 6}
	if !almostEqual(square.Area(), 36) || !almostEqual(square.Perimeter(), 24) {
		t.Errorf("Square got area=%.2f perimeter=%.2f", square.Area(), square.Perimeter())
	}

	// 3-4-5 right triangle -> Area = 6, Perimeter = 12
	tri := Triangle{SideA: 3, SideB: 4, SideC: 5}
	if !almostEqual(tri.Area(), 6) || !almostEqual(tri.Perimeter(), 12) {
		t.Errorf("Triangle (3,4,5) got area=%.4f perimeter=%.4f", tri.Area(), tri.Perimeter())
	}

	// Scalene triangle (7, 8, 9) -> s = 12, Area = sqrt(12*5*4*3) = sqrt(720)
	tri2 := Triangle{SideA: 7, SideB: 8, SideC: 9}
	expectedArea2 := math.Sqrt(720)
	if !almostEqual(tri2.Area(), expectedArea2) || !almostEqual(tri2.Perimeter(), 24) {
		t.Errorf("Triangle (7,8,9) got area=%.4f perimeter=%.4f", tri2.Area(), tri2.Perimeter())
	}
}

func TestShapesSliceAndTypes(t *testing.T) {
	list := []Shape{
		Rectangle{Width: 2, Height: 4},
		Circle{Radius: 1},
		Square{Side: 3},
		Triangle{SideA: 3, SideB: 4, SideC: 5},
	}

	expectedTypes := []string{"Rectangle", "Circle", "Square", "Triangle"}
	for i, s := range list {
		if got := ShapeType(s); got != expectedTypes[i] {
			t.Errorf("index %d: expected %s, got %s", i, expectedTypes[i], got)
		}
	}
}

func TestInvalidShapesReturnZero(t *testing.T) {
	invalidShapes := []Shape{
		Rectangle{Width: -5, Height: 3},
		Rectangle{Width: 0, Height: 3},
		Circle{Radius: -2},
		Square{Side: 0},
		Triangle{SideA: 1, SideB: 2, SideC: 10}, // violates triangle inequality
		Triangle{SideA: -3, SideB: 4, SideC: 5},
	}

	for _, s := range invalidShapes {
		if s.Area() != 0 || s.Perimeter() != 0 {
			t.Errorf("expected 0 area and perimeter for invalid shape %+v, got area=%.2f perimeter=%.2f",
				s, s.Area(), s.Perimeter())
		}
	}
}
