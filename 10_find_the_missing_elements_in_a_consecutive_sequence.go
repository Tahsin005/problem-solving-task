package main

import (
	"fmt"
)

func find_missing_elements(arr []int) []int {
	if len(arr) == 0 {
		return []int{}
	}

	arr_set := make(map[int]bool)
	min, max := arr[0], arr[0]
	for _, x := range arr {
		arr_set[x] = true
		if x < min {
			min = x
		}
		if x > max {
			max = x
		}
	}

	missing := []int{}
	for i := min + 1; i < max; i++ {
		if !arr_set[i] {
			missing = append(missing, i)
		}
	}

	return missing
}

func main() {
	fmt.Println(find_missing_elements([]int{1, 2, 4, 5, 6, 8, 9, 10}))
	fmt.Println(find_missing_elements([]int{10, 8, 6, 5, 4, 2, 1, 9})) // Unsorted
	fmt.Println(find_missing_elements([]int{1, 2, 3, 4, 5}))
}
