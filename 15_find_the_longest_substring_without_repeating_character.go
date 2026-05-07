package main

import (
	"fmt"
)

func longestSubstring(s string) string {
	lastSeen := make(map[rune]int)
	start := 0
	maxLen := 0
	resultStart := 0

	runes := []rune(s)

	for end, char := range runes {
		if index, found := lastSeen[char]; found && index >= start {
			start = index + 1
		}

		lastSeen[char] = end

		if end-start+1 > maxLen {
			maxLen = end - start + 1
			resultStart = start
		}
	}

	return string(runes[resultStart : resultStart+maxLen])
}

func main() {
	fmt.Println(longestSubstring("abcabcbb"))
	fmt.Println(longestSubstring("bbbbb"))
	fmt.Println(longestSubstring("pwwkew"))
}
