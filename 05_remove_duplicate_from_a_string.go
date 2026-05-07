package main

import "fmt"

func remove_duplicate(str string) string {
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
	fmt.Println(remove_duplicate("hello"))
	fmt.Println(remove_duplicate("programming"))
	fmt.Println(remove_duplicate("racecar"))
}