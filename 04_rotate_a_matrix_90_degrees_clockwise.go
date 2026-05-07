package main

import "fmt"

func rotate_matrix_clockwise(matrix [][]int) [][]int {
	n, m := len(matrix), len(matrix[0])
	
	rotated := make([][]int, m)
	
	for i := range rotated {
		rotated[i] = make([]int, n)
	}
	
	for i := range matrix {
		for j := range matrix[i] {
			rotated[j][n - i - 1] = matrix[i][j]
		}
	}
	
	return rotated
}

func main() {
	matrix1 := [][]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}
	
	fmt.Println(rotate_matrix_clockwise(matrix1))

	matrix2 := [][]int{
		{1, 2, 3, 4},
		{5, 6, 7, 8},
		{9, 10, 11, 12},
	}
	
	fmt.Println(rotate_matrix_clockwise(matrix2))
	
}