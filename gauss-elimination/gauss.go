package main

import (
	"fmt"
)

func main() {
	const n = 5

	matrix := [n][n + 1]float64{
		{2, 7, -1, 3, 1, 5},
		{2, 3, 4, 1, 7, 7},
		{6, 2, -3, 2, -1, 2},
		{2, 1, 2, -1, 2, 3},
		{3, 4, 1, -2, 1, 4},
	}

	fmt.Println("Initial Matrix:")
	printMatrix(matrix)

	// k - pivot
	for k := 0; k < n; k++ {

		// i - below pivot
		for i := k + 1; i < n; i++ {

			// calc elimination factor
			factor := matrix[i][k] / matrix[k][k]

			// update row i elements
			for j := k; j < n+1; j++ {
				matrix[i][j] = matrix[i][j] - factor*matrix[k][j]
			}
		}
	}

	fmt.Println("\nTriangular Form:")
	printMatrix(matrix)

	// x: solution vector
	x := [n]float64{}

	// loop bottom-up (from last row to first)
	for i := n - 1; i >= 0; i-- {

		// start sum with RHS value (last column)
		sum := matrix[i][n]

		// subtract known vars (right side of diag)
		for j := i + 1; j < n; j++ {
			sum = sum - matrix[i][j]*x[j]
		}

		// divide by diagonal element to get x[i]
		x[i] = sum / matrix[i][i]
	}

	fmt.Println("\n--- roots ---")
	for i := 0; i < n; i++ {
		fmt.Printf("x%d = %.5f\n", i+1, x[i])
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
