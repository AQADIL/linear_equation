package main

import (
	"fmt"
)

func getDeterminant(a, b, c, d float64) float64 {
	return a*d - b*c
}

func main() {
	var a11 float64 = 3
	var a12 float64 = -2
	var b1 float64 = 5

	var a21 float64 = 1
	var a22 float64 = 4
	var b2 float64 = 11

	D := getDeterminant(a11, a12, a21, a22)

	Dx := getDeterminant(b1, a12, b2, a22)

	Dy := getDeterminant(a11, b1, a21, b2)

	fmt.Printf("D  = %.2f\n", D)
	fmt.Printf("Dx = %.2f\n", Dx)
	fmt.Printf("Dy = %.2f\n", Dy)

	if D == 0 {
		fmt.Println("error: det eq to zero")
	} else {
		x := Dx / D
		y := Dy / D
		fmt.Println("\nroots")
		fmt.Printf("x = %.2f\n", x)
		fmt.Printf("y = %.2f\n", y)
	}
}
