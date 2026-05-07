package main

import (
	"fmt"
	"sort"
)

func longest_increasing_subsequence(arr []int) int {
	if len(arr) == 0 {
		return 0
	}

	tails := make([]int, 0)

	for _, x := range arr {
		i := sort.SearchInts(tails, x)

		if i < len(tails) {
			tails[i] = x
		} else {
			tails = append(tails, x)
		}
	}

	fmt.Println(tails)

	return len(tails)
}

func main() {
	fmt.Println(longest_increasing_subsequence([]int{10, 22, 9, 33, 21, 50, 41, 60}))
	fmt.Println(longest_increasing_subsequence([]int{3, 10, 2, 1, 20}))
	fmt.Println(longest_increasing_subsequence([]int{3, 2, 1}))
}
