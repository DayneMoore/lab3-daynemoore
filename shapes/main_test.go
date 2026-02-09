package main

import (
	"math"
	"testing"
)

const tol = 0.0001

//AREA TESTS

func TestArea(t *testing.T) {
	tests := []struct {
		name     string
		actual   float64
		expected float64
	}{
		{
			name:     "Rectangle Area",
			actual:   Rectangle{width: 4, height: 5}.Area(),
			expected: 20,
		},
		{
			name:     "Circle Area",
			actual:   Circle{radius: 3}.Area(),
			expected: math.Pi * 3 * 3,
		},
		{
			name:     "Triangle Area",
			actual:   Triangle{base: 6, height: 4}.Area(),
			expected: 12,
		},
	}

	for _, tt := range tests {
		if math.Abs(tt.actual-tt.expected) > tol {
			t.Errorf("%s failed: expected %.4f, got %.4f",
				tt.name, tt.expected, tt.actual)
		}
	}
}

//PERIMETER TESTS

func TestPerimeter(t *testing.T) {
	tests := []struct {
		name     string
		actual   float64
		expected float64
	}{
		{
			name:     "Rectangle Perimeter",
			actual:   Rectangle{width: 4, height: 5}.Perimeter(),
			expected: 18,
		},
		{
			name:     "Circle Perimeter",
			actual:   Circle{radius: 3}.Perimeter(),
			expected: 2 * math.Pi * 3,
		},
		{
			name:     "Triangle Perimeter",
			actual:   Triangle{base: 6, height: 4}.Perimeter(),
			expected: 18,
		},
	}

	for _, tt := range tests {
		if math.Abs(tt.actual-tt.expected) > tol {
			t.Errorf("%s failed: expected %.4f, got %.4f",
				tt.name, tt.expected, tt.actual)
		}
	}
}

// SCALE TESTS

func TestScale(t *testing.T) {
	tests := []struct {
		name   string
		scale  float64
		check  func() bool
	}{
		{
			name:  "Rectangle Scale",
			scale: 2,
			check: func() bool {
				r := Rectangle{width: 4, height: 5}
				r.Scale(2)
				return r.width == 8 && r.height == 10
			},
		},
		{
			name:  "Circle Scale",
			scale: 2,
			check: func() bool {
				c := Circle{radius: 3}
				c.Scale(2)
				return c.radius == 6
			},
		},
		{
			name:  "Triangle Scale",
			scale: 0.5,
			check: func() bool {
				tg := Triangle{base: 6, height: 4}
				tg.Scale(0.5)
				return tg.base == 3 && tg.height == 2
			},
		},
	}

	for _, tt := range tests {
		if !tt.check() {
			t.Errorf("%s failed", tt.name)
		}
	}
}
