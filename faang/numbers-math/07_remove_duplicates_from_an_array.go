package main

import "fmt"

func removeDuplicatesMap(arr []int) []int {
	seen := make(map[int]bool)
	result := []int{}

	for _, v := range arr {
		if !seen[v] {
			seen[v] = true
			result = append(result, v)
		}
	}

	return result
}

func main() {
	fmt.Println(removeDuplicatesMap([]int{1, 2, 2, 3, 1, 4, 4, 5}))
}