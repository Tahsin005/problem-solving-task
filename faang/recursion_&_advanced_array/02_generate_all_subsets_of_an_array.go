package main

import "fmt"

func subsets(nums []int) [][]int {
	n := len(nums)
	total := 1 << n
	result := [][]int{}

	for mask := 0; mask < total; mask++ {
		subset := []int{}

		for i := 0; i < n; i++ {
			if mask&(1<<i) != 0 {
				subset = append(subset, nums[i])
			}
		}

		result = append(result, subset)
	}

	return result
}

func main() {
	fmt.Println(subsets([]int{1, 2, 3}))
}