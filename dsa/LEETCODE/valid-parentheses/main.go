package main

import (
	"fmt"

	goutils "dsa/go-utils"
)

func isValid(s string) bool {
	stack := goutils.Stack[byte]{}
    for i:=0; i<len(s); i++ {
		ch := s[i]

		if isOpeningBracket(ch) {
			stack.Push(ch)
		}else {
			top, status := stack.Peek()

			// handle cases where stack gets empty in mid like "(()))" 
			if status == false {
				return false
			} 

			matchingPair := getMatchingClosingPair(top)

			// mismatch between opening and closing bracket
			if matchingPair != ch {
				return false
			}

			stack.Pop()
		}
	}
	// stack is non Empty for cases like "(())(("
	return stack.IsEmpty()
}

func isOpeningBracket(ch byte) bool{
	return ch == '(' || ch == '{' || ch == '['
}

func getMatchingClosingPair(ch byte) (byte) {
	if ch == '(' {
		return ')'
	}else if(ch == '{') {
		return  '}'
	}else {
		return ']'
	}
}

func main() {
	s := "()"
	ans := isValid(s)
	fmt.Println("ans: ",ans)
}
