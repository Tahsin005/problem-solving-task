package main

import "fmt"

func moveAllZerosToEnd(arr []int) []int {
    n := len(arr)
    count := 0

    for i := 0; i < n; i++ {
        if arr[i] != 0 {
            arr[count] = arr[i]
            count++
        }
    }

    for count < n {
        arr[count] = 0
        count++
    }

    return arr
}

func main() {
    fmt.Println(moveAllZerosToEnd([]int{0, 1, 0, 3, 12}))
    fmt.Println(moveAllZerosToEnd([]int{0, 0, 0, 1, 2}))
    fmt.Println(moveAllZerosToEnd([]int{1, 2, 3, 4}))
}
