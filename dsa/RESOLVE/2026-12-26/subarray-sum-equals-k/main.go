package main

import "fmt"

// LC 560: https://leetcode.com/problems/subarray-sum-equals-k/

func subarraySum(nums []int, k int) int {
	cur := 0
	ans := 0
	countMap := make(map[int]int)
	countMap[0] = 1
	for _, val := range nums {
		cur += val
		ans = ans + countMap[cur-k]
		countMap[cur]++
	}
	return ans
}

func main() {
	fmt.Println(subarraySum([]int{1, 1, 1}, 2))
}
