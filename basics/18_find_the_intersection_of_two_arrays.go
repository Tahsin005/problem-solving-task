package main

import "fmt"

func findIntersection(arr1, arr2 []int) []int {
	set := make(map[int]bool)
	intersection := []int{}

	for _, x := range arr1 {
		set[x] = true
	}

	for _, x := range arr2 {
		if set[x] {
			intersection = append(intersection, x)
			delete(set, x)
		}
	}

	return intersection
}

func main() {
	fmt.Println(findIntersection([]int{1, 2, 3, 4, 5}, []int{4, 5, 6, 7, 8}))
	fmt.Println(findIntersection([]int{1, 2, 2, 1}, []int{2, 2}))
}
