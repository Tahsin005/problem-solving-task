package main

import (
	"fmt"
	"sort"
)

func sortString(s string) string {
	r := []rune(s)
	sort.Slice(r, func(i, j int) bool {
		return r[i] < r[j]
	})
	return string(r)
}

func groupAnagrams(strs []string) [][]string {
	groups := make(map[string][]string)

	for _, s := range strs {
		key := sortString(s)
		groups[key] = append(groups[key], s)
	}

	result := [][]string{}
	for _, v := range groups {
		result = append(result, v)
	}

	return result
}

func main() {
	fmt.Println(groupAnagrams([]string{"eat", "tea", "tan", "ate", "nat", "bat"}))
	fmt.Println(groupAnagrams([]string{"", ""}))
	fmt.Println(groupAnagrams([]string{"a"}))
}