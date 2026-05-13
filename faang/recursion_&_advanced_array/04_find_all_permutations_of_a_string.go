package main

import "fmt"

func permute(s []rune, l int, result *[]string) {
	if l == len(s) {
		*result = append(*result, string(s))
		return
	}

	for i := l; i < len(s); i++ {
		s[l], s[i] = s[i], s[l]
		permute(s, l + 1, result)
		s[l], s[i] = s[i], s[l]
	}
}

func main() {
	var result []string
	str := "abc"

	permute([]rune(str), 0, &result)

	fmt.Println(result)
}