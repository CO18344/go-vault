package main

import "fmt"

func subarraySum(nums []int, k int) int {
	ans := 0
	for i:=0; i<len(nums); i++ {
		sum:=0
		for j:=i; j<len(nums); j++ {
			sum += nums[j]
			if sum == k {
				ans++
			}
		}
	}
	return ans
}

func subarraySumV2(nums []int, k int) int {
	count := make(map[int]int, 0)
	count[0] = 1

	ans:=0
	curr:=0
	for _,val := range nums {
		curr += val 
		if count[curr-k] > 0 {
			ans += count[curr-k]
		}
		count[curr]++
	}
	return ans
}

func main() {
	fmt.Println(subarraySumV2([]int{1,2,3}, 3))
}