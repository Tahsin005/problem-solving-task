package main

import "fmt"

func Map[T any, U any](arr []T, fn func(val T, index int, original []T) U) []U {
	result := make([]U, len(arr))
	for i, v := range arr {
		result[i] = fn(v, i, arr)
	}
	return result
}

func main() {
	nums := []int{1, 2, 3, 4, 5}
	doubled := Map(nums, func(n int, _ int, _ []int) int {
		return n * 2
	})
	fmt.Printf("Original: %v, Doubled: %v\n", nums, doubled)

	stringified := Map(nums, func(n int, i int, _ []int) string {
		return fmt.Sprintf("Item %d: %d", i, n)
	})
	fmt.Printf("Stringified: %v\n", stringified)
	
	words := []string{"apple", "banana", "cherry"}
	lengths := Map(words, func(s string, _ int, _ []string) int {
		return len(s)
	})
	fmt.Printf("Words: %v, Lengths: %v\n", words, lengths)
}
