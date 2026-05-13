package main

import (
	"fmt"
	"strings"
)

func reverseWord(str string) string {
	words := strings.Split(str, " ")
	reversedWords := []string{}

	for i := len(words) - 1; i >= 0; i-- {
		reversedWords = append(reversedWords, words[i])
	}

	return strings.Join(reversedWords, " ")
}

func main() {
	fmt.Println(reverseWord("Hello World!"))
	fmt.Println(reverseWord("The quick brown fox jumps over the lazy dog."))
	fmt.Println(reverseWord("You got mugged, bruh!"))
}