package main

import "fmt"

func removeDuplicate(str string) string {
	m := make(map[string]int)
	res := ""
	
	for _, char := range str {
		if m[string(char)] == 0 {
			res += string(char)
			m[string(char)] = 1
		}
	}
	
	return res
}

func main() {
	fmt.Println(removeDuplicate("hello"))
	fmt.Println(removeDuplicate("programming"))
	fmt.Println(removeDuplicate("racecar"))
}