package main
import(
	"math"
)
//define struct types
type Rectangle struct {
	width float64
	height float64
}

type Circle struct {
	radius float64
}

type Triangle struct {
	base float64
	height float64
}

//implementations methods with value receivers
//functions to calculate the area
func (r Rectangle) Area() float64 {
	return r.width * r.height
}
func (c Circle) Area() float64 {
	return math.Pi * c.radius * c.radius
} 
func (t Triangle) Area() float64 {
	return 0.5 * t.base * t.height
}

//functions to calculate the perimeter 
func (r Rectangle) Perimeter() float64 {
	return 2 * (r.width + r.height)
}
func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.radius
} 
func (t Triangle) Perimeter() float64 {
	return 3 * t.base
}

//pointer recievers for each struct
func (r *Rectangle) Scale(factor float64) {
    r.width *= factor
    r.height *= factor
}
func (c *Circle) Scale(factor float64) {
    c.radius *= factor
}
func (t *Triangle) Scale(factor float64) {
	t.base *= factor
	t.height *= factor
}

