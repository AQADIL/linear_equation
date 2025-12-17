package main

import (
	"fmt"
	"math"
)

func main() {
	const n = 4

	matrix := [n][n + 1]float64{
		{0, 2, 0, 1, 0},
		{2, 2, 3, 2, -2},
		{4, -3, 0, 1, -7},
		{6, 1, -6, -5, 6},
	}

	fmt.Println("Initial Matrix:")
	printMatrix(matrix)

	for k := 0; k < n; k++ {

		// 1. pivoting
		maxRow := k
		for i := k + 1; i < n; i++ {
			if math.Abs(matrix[i][k]) > math.Abs(matrix[maxRow][k]) {
				maxRow = i
			}
		}
		// swap rows
		matrix[k], matrix[maxRow] = matrix[maxRow], matrix[k]

		// 2. NORMALIZATION (Make the diagonal element 1)
		pivot := matrix[k][k]
		for j := k; j < n+1; j++ {
			matrix[k][j] = matrix[k][j] / pivot
		}

		// 3. ELIMINATION (Make zeros ABOVE and BELOW the pivot)
		for i := 0; i < n; i++ {
			// Skip the pivot row itself
			if i != k {
				factor := matrix[i][k]
				for j := k; j < n+1; j++ {
					matrix[i][j] = matrix[i][j] - factor*matrix[k][j]
				}
			}
		}
	}

	fmt.Println("\nFinal Identity Matrix:")
	printMatrix(matrix)

	fmt.Println("\n--- roots ---")
	for i := 0; i < n; i++ {
		// The answer is the last element in the row
		fmt.Printf("x%d = %.4f\n", i+1, matrix[i][n])
	}
}

// Helper: print 4x5 matrix
func printMatrix(m [4][5]float64) {
	for i := 0; i < 4; i++ {
		for j := 0; j < 5; j++ {
			fmt.Printf("%8.4f ", m[i][j])
		}
		fmt.Println()
	}
}
