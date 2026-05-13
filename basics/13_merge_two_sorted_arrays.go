package main

import (
	"fmt"
)

func mergeSortedArrays(arr1 []int, arr2 []int) []int {
	merged := make([]int, len(arr1)+len(arr2))
	i, j, k := 0, 0, 0
	for i < len(arr1) && j < len(arr2) {
		if arr1[i] < arr2[j] {
			merged[k] = arr1[i]
			i++
		} else {
			merged[k] = arr2[j]
			j++
		}
		k++
	}
	for i < len(arr1) {
		merged[k] = arr1[i]
		i++
		k++
	}
	for j < len(arr2) {
		merged[k] = arr2[j]
		j++
		k++
	}
	return merged
}

func main() {
	fmt.Println(mergeSortedArrays([]int{1, 2, 4, 5}, []int{1, 3, 4, 6}))
	fmt.Println(mergeSortedArrays([]int{1, 3, 5}, []int{2, 4, 6}))
}