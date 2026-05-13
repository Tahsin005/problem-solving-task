package main

import (
	"fmt"
	"strings"
	"unicode"
)

func capitalizeWords(s string) string {
	words := strings.Fields(s)

	for i, w := range words {
		r := []rune(w)
		if len(r) > 0 {
			r[0] = unicode.ToUpper(r[0])
		}
		words[i] = string(r)
	}

	return strings.Join(words, " ")
}

func main() {
	fmt.Println(capitalizeWords("hello world"))
	fmt.Println(capitalizeWords("go is awesome"))
	fmt.Println(capitalizeWords("a man a plan a canal panama"))
	fmt.Println(capitalizeWords("  multiple   spaces here "))
}