package main

import "fmt"

func isPerfectSquare(n int) bool {
	if n < 0 {
		return false
	}
	if n == 0 {
		return true
	}

	for i := 1; (i * i) <= n; i++ {
		if (i * i) == n {
			return true
		}
	}
	return false
}

func main() {
	fmt.Println(isPerfectSquare(16))
	fmt.Println(isPerfectSquare(14))
}