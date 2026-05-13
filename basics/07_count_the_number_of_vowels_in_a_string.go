package main

import (
	"fmt"
	"unicode"
)

func countVowels(str string) int {
	count := 0
	for _, char := range str {
		char = unicode.ToLower(char)
		if char == 'a' || char == 'e' || char == 'i' || char == 'o' || char == 'u' {
			count++
		}
	}
	return count
}

func main() {
	fmt.Println(countVowels("Hello World!"))
	fmt.Println(countVowels("Programming is fun!"))
	fmt.Println(countVowels("rhythm"))
}