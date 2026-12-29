package main

import (
	"fmt"
	"unicode"
)

func isAlphanumeric(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

func isPalindrome(s string) bool {
	left := 0
	right := len(s) - 1

	// isValidPalindrome := true
	// for(left <= right) {

	// 	for left <= right && !isAlphanumeric(rune(s[left])){
	// 		left++
	// 	}

	// 	for left <= right && !isAlphanumeric(rune(s[right])){
	// 		right--
	// 	}

	// 	if left > right {
	// 		break
	// 	}

	// 	leftLower := unicode.ToLower(rune(s[left]))
	// 	rightLower := unicode.ToLower(rune(s[right]))

	// 	if leftLower != rightLower{
	// 		isValidPalindrome = false
	// 		break
	// 	}

	// 	left++
	// 	right--
	// }

	// return isValidPalindrome
	for left < right {
		switch {
		case !isAlphanumeric(rune(s[left])):
			left++
		case !isAlphanumeric(rune(s[right])):
			right--
		case unicode.ToLower(rune(s[left])) != unicode.ToLower(rune(s[right])):
			return false
		default:
			left++
			right--
		}
	}
	return true
}

func main() {
	fmt.Println(isPalindrome("A man, a plan, a canal: Panama"))
}
