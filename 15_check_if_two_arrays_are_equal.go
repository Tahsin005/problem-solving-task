package main

import "fmt"

func areEqual(arr1, arr2 []int) bool {
    if len(arr1) != len(arr2) {
        return false
    }

    freq1 := make(map[int]int)
    freq2 := make(map[int]int)

    for _, x := range arr1 {
        freq1[x]++
    }

    for _, x := range arr2 {
        freq2[x]++
    }

    for k, v := range freq1 {
        if freq2[k] != v {
            return false
        }
    }

    return true
}

func main() {
    fmt.Println(areEqual([]int{1, 2, 5, 4, 0}, []int{4, 5, 2, 0, 1})) 
    fmt.Println(areEqual([]int{1, 2, 3}, []int{1, 2, 4}))
    fmt.Println(areEqual([]int{1, 2}, []int{1, 2, 3})) 
}
