package main

import "fmt"

func find_all_pairs(arr []int, sum int) [][]int {
	pairs := [][]int{}
	
	for i := 0; i < len(arr); i++ {
		for j := i + 1; j < len(arr); j++ {
			if arr[i] + arr[j] == sum {
				pairs = append(pairs, []int{arr[i], arr[j]})
			}
		}
	}
	
	return pairs
}

func main() {
	fmt.Println(find_all_pairs([]int{1, 5, 7, -1, 5}, 6))
	fmt.Println(find_all_pairs([]int{1, 1, 1, 1}, 2))
}