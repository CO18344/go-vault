package main

import "fmt"

func longestConsecutive(nums []int) int {
	reverseMap := make(map[int]bool,0)

	for _,val := range nums {
		reverseMap[val] = true
	}

	ans:=0
	for key,_ := range reverseMap {
		currAns:=0
		currVal:=key
		if !reverseMap[currVal-1] {
			for reverseMap[currVal] {
				currAns++
				currVal++
			}
			ans = max(ans, currAns)
		}
	}

	return ans
}

func main() {
	fmt.Println(longestConsecutive([]int{100, 4, 200, 1, 3, 2}))
}