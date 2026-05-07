package main

import "fmt"

func is_palindrome(arr []int) bool {
	for i := 0; i < len(arr) / 2; i++ {
		if arr[i] != arr[len(arr) - i - 1] {
			return false
		}
	}
	return true
}

func main() {
	fmt.Println(is_palindrome([]int{1, 2, 3, 2, 1}))
	fmt.Println(is_palindrome([]int{1, 2, 3, 4, 5}))
	fmt.Println(is_palindrome([]int{1}))
}