package main

import "fmt"

func findFirstNonRepeatingCharacter(s string) string {
	freq := make(map[rune]int)
	for _, r := range s {
		freq[r]++
	}

	for _, r := range s {
		if freq[r] == 1 {
			return string(r)
		}
	}

	return ""
}

func main() {
	fmt.Println(findFirstNonRepeatingCharacter("leetcode"))
	fmt.Println(findFirstNonRepeatingCharacter("loveleetcode"))
}