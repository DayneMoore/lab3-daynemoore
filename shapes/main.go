package main

import(
	"fmt"
	//"math"
)




func main() {
	// Create shapes
	rect := Rectangle{width: 4, height: 5}
	circ := Circle{radius: 3}
	tri := Triangle{base: 6, height: 4}

	// Print original values
	fmt.Printf("Rectangle: Area = %.2f, Perimeter = %.2f\n",
		rect.Area(), rect.Perimeter())

	fmt.Printf("Circle: Area = %.2f, Perimeter = %.2f\n",
		circ.Area(), circ.Perimeter())

	fmt.Printf("Triangle: Area = %.2f, Perimeter = %.2f\n",
		tri.Area(), tri.Perimeter())

	// Scale one shape
	rect.Scale(2)

	fmt.Println("\nAfter scaling rectangle by factor of 2:")
	fmt.Printf("Rectangle: Area = %.2f, Perimeter = %.2f\n",
		rect.Area(), rect.Perimeter())
}