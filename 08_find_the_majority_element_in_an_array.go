package main

import "fmt"

func findMajorityElement(arr []int) int {
	m := make(map[int]int)
	
	for _, x := range arr {
		m[x]++
	}
	
	n := len(arr)
	
	for k, v := range m {
		if v > n/2 {
			return k
		}
	}
	
	return -1
}

func main() {
	fmt.Println(findMajorityElement([]int{2, 2, 1, 1, 1, 2, 2}))
	fmt.Println(findMajorityElement([]int{3, 3, 4, 2, 4, 4, 2, 4, 4}))
	fmt.Println(findMajorityElement([]int{1, 2, 3, 4}))
}
