package main

import "fmt"

func rotateString(str string, k int) string {
	k = (k + 1) % len(str)
	return str[k:] + str[:k]
}

func main() {
	fmt.Println(rotateString("hello", 2))
	fmt.Println(rotateString("programming", 3))
	fmt.Println(rotateString("racecar", 4))
}