package main

import (
	"fmt"
	"strings"
)

func reverse_word(str string) string {
	words := strings.Split(str, " ")
	reversed_words := []string{}

	for i := len(words) - 1; i >= 0; i-- {
		reversed_words = append(reversed_words, words[i])
	}

	return strings.Join(reversed_words, " ")
}

func main() {
	fmt.Println(reverse_word("Hello World!"))
	fmt.Println(reverse_word("The quick brown fox jumps over the lazy dog."))
	fmt.Println(reverse_word("You got mugged, bruh!"))
}