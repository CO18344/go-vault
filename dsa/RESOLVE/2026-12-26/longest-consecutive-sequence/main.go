package main

import "fmt"

// LC 128: https://leetcode.com/problems/longest-consecutive-sequence/

func longestConsecutive(nums []int) int {
	// panic("TODO")
	reverseMap := make(map[int]bool)
	for _, val := range nums {
		reverseMap[val] = true
	}

	longestConsecutiveLen := 0
	for key, _ := range reverseMap {
		if !reverseMap[key-1] {
			cur := key
			consecutiveLen := 0
			for reverseMap[cur] {
				consecutiveLen++
				cur++
			}
			longestConsecutiveLen = max(longestConsecutiveLen, consecutiveLen)
		}
	}
	return longestConsecutiveLen
}

func main() {
	fmt.Println(longestConsecutive([]int{100, 4, 200, 1, 3, 2}))
}
