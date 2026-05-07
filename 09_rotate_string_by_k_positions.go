package main

import "fmt"

func rotate_string_by_k_position(str string, k int) string {
	k = (k + 1) % len(str)
	return str[k:] + str[:k]
}

func main() {
	fmt.Println(rotate_string_by_k_position("hello", 2))
	fmt.Println(rotate_string_by_k_position("programming", 3))
	fmt.Println(rotate_string_by_k_position("racecar", 4))
}