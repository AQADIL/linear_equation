package main

import (
	"fmt"
)

func getDeterminant3x3(a, b, c, d, e, f, g, h, i float64) float64 {
	// a * (ei - fh) - b * (di - fg) + c * (dh - eg)
	part1 := a * (e*i - f*h)
	part2 := b * (d*i - f*g)
	part3 := c * (d*h - e*g)

	return part1 - part2 + part3
}

func main() {

	var a11, a12, a13 float64 = 1, 1, 1
	var b1 float64 = 6

	var a21, a22, a23 float64 = 2, -1, 1
	var b2 float64 = 3

	var a31, a32, a33 float64 = 1, 2, -1
	var b3 float64 = 2

	D := getDeterminant3x3(
		a11, a12, a13,
		a21, a22, a23,
		a31, a32, a33,
	)

	fmt.Printf("D = %.0f\n", D)

	if D == 0 {
		fmt.Println("error: det eq to zero")
		return
	}

	Dx := getDeterminant3x3(
		b1, a12, a13,
		b2, a22, a23,
		b3, a32, a33,
	)

	Dy := getDeterminant3x3(
		a11, b1, a13,
		a21, b2, a23,
		a31, b3, a33,
	)

	Dz := getDeterminant3x3(
		a11, a12, b1,
		a21, a22, b2,
		a31, a32, b3,
	)

	fmt.Printf("Dx = %.0f\n", Dx)
	fmt.Printf("Dy = %.0f\n", Dy)
	fmt.Printf("Dz = %.0f\n", Dz)

	x := Dx / D
	y := Dy / D
	z := Dz / D

	fmt.Println("\nroots:")
	fmt.Printf("x = %.0f\n", x)
	fmt.Printf("y = %.0f\n", y)
	fmt.Printf("z = %.0f\n", z)
}
