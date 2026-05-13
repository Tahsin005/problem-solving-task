package main

import (
	"fmt"
	"unicode"
)

func isAnagram(s1, s2 string) bool {
	count := make(map[rune]int)

	for _, ch := range s1 {
		if unicode.IsLetter(ch) || unicode.IsDigit(ch) {
			count[unicode.ToLower(ch)]++
		}
	}

	for _, ch := range s2 {
		if unicode.IsLetter(ch) || unicode.IsDigit(ch) {
			count[unicode.ToLower(ch)]--
		}
	}

	for _, v := range count {
		if v != 0 {
			return false
		}
	}

	return true
}

func main() {
	fmt.Println(isAnagram("listen", "silent"))
	fmt.Println(isAnagram("hello", "bello"))
	fmt.Println(isAnagram("Dormitory", "Dirty room"))
	fmt.Println(isAnagram("Triangle", "Integral"))
	fmt.Println(isAnagram("apple", "pale"))
}