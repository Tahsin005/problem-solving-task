package main

import "fmt"

func reverseString(s string) string {
	runeS := []rune(s)
	for i, j := 0, len(runeS)-1; i < j; i, j = i+1, j-1 {
		runeS[i], runeS[j] = runeS[j], runeS[i]
	}
	return string(runeS)
}

func main() {
	fmt.Println(reverseString("hello"))
	fmt.Println(reverseString("world"))
}
