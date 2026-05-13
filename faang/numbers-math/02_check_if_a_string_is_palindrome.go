package main

import (
	"fmt"
	"unicode"
)

// ignoring case, spaces and punctuation
func isPalindrome(s string) bool {
	var cleaned []rune

	for _, ch := range s {
		if unicode.IsLetter(ch) || unicode.IsDigit(ch) {
			cleaned = append(cleaned, unicode.ToLower(ch))
		}
	}

	for i, j := 0, len(cleaned)-1; i < j; i, j = i+1, j-1 {
		if cleaned[i] != cleaned[j] {
			return false
		}
	}

	return true
}

func main() {
	fmt.Println(isPalindrome("madam"))                         // true
	fmt.Println(isPalindrome("world"))                         // false
	fmt.Println(isPalindrome("Madam"))                         // true
	fmt.Println(isPalindrome("A man, a plan, a canal: Panama")) // true
	fmt.Println(isPalindrome("No lemon, no melon"))            // true
	fmt.Println(isPalindrome("Was it a car or a cat I saw?"))  // true
	fmt.Println(isPalindrome("12321"))                         // true
	fmt.Println(isPalindrome("12345"))                         // false
	fmt.Println(isPalindrome("Race a car"))                    // false
}