package main

import "fmt"

func climbStairs(n int, memo map[int]int) int {
	if n <= 2 {
		return n
	}

	if val, ok := memo[n]; ok {
		return val
	}

	memo[n] = climbStairs(n - 1, memo) + climbStairs(n - 2, memo)
	return memo[n]
}

func main() {
	fmt.Println(climbStairs(2, map[int]int{}))
	fmt.Println(climbStairs(3, map[int]int{}))
	fmt.Println(climbStairs(5, map[int]int{}))
	fmt.Println(climbStairs(10, map[int]int{}))
}