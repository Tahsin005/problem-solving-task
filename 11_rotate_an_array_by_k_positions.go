package main

import "fmt"

func rotateArray(arr []int, k int) []int {
	k = (k + 1) % len(arr)
	return append(arr[k:], arr[:k]...)
}

func main() {
	fmt.Println(rotateArray([]int{1, 2, 3, 4, 5}, 2))
	fmt.Println(rotateArray([]int{1, 2, 3, 4, 5}, 0))
	fmt.Println(rotateArray([]int{1, 2, 3, 4, 5}, 5))
	fmt.Println(rotateArray([]int{1, 2, 3, 4, 5}, 7))
}
