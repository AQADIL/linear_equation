package main

import (
	"fmt"
	"math"
)

func main() {
	const n = 5

	matrix := [n][n + 1]float64{
		{0, 7, -1, 3, 1, 5},
		{2, 3, 4, 1, 7, 7},
		{6, 2, 0, 2, -1, 2},
		{2, 1, 2, 0, 2, 3},
		{3, 4, 1, -2, 1, 4},
	}

	fmt.Println("Initial Matrix:")
	printMatrix(matrix)

	for k := 0; k < n; k++ {

		// Find row with max value in column k
		maxRow := k
		for i := k + 1; i < n; i++ {
			if math.Abs(matrix[i][k]) > math.Abs(matrix[maxRow][k]) {
				maxRow = i
			}
		}

		matrix[k], matrix[maxRow] = matrix[maxRow], matrix[k]
		// end pivoting logic

		// standard elimination loop
		for i := k + 1; i < n; i++ {
			factor := matrix[i][k] / matrix[k][k]
			for j := k; j < n+1; j++ {
				matrix[i][j] = matrix[i][j] - factor*matrix[k][j]
			}
		}
	}

	fmt.Println("\nAfter Pivoting & Elimination:")
	printMatrix(matrix)

	// back substitution
	x := [n]float64{}

	for i := n - 1; i >= 0; i-- {
		sum := matrix[i][n]
		for j := i + 1; j < n; j++ {
			sum = sum - matrix[i][j]*x[j]
		}
		x[i] = sum / matrix[i][i]
	}

	fmt.Println("\n--- roots ---")
	for i := 0; i < n; i++ {
		fmt.Printf("x%d = %.6f\n", i+1, x[i])
	}
}

func printMatrix(m [5][6]float64) {
	for i := 0; i < 5; i++ {
		for j := 0; j < 6; j++ {
			fmt.Printf("%8.2f ", m[i][j])
		}
		fmt.Println()
	}
}
