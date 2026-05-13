package main

import (
	"fmt"
	"sort"
	"unicode"
)

func countCharacterFrequency(s string) map[rune]int {
	counts := make(map[rune]int)

	for _, ch := range s {
		if unicode.IsLetter(ch) || unicode.IsDigit(ch) {
			counts[unicode.ToLower(ch)]++
		}
	}

	return counts
}

func printFrequency(freq map[rune]int) {
	keys := make([]rune, 0, len(freq))
	for ch := range freq {
		keys = append(keys, ch)
	}

	sort.Slice(keys, func(i, j int) bool {
		return keys[i] < keys[j]
	})

	for _, ch := range keys {
		fmt.Printf("%c : %d\n", ch, freq[ch])
	}
	fmt.Println()
}

func main() {
	printFrequency(countCharacterFrequency("hello"))
	printFrequency(countCharacterFrequency("world"))
	printFrequency(countCharacterFrequency("Hello World!"))
}