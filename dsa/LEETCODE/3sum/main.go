package main

import (
	"fmt"
	"slices"
)

func threeSum(nums []int) [][]int {
	slices.Sort(nums)
	ans := make([][]int, 0)
	for i := 0; i < len(nums); i++ {
		if i > 0 && nums[i] == nums[i-1] {
			continue
		}
		ans = append(ans, twoSumHelper(nums, -nums[i], i+1)...)
	}

	return ans
}

func twoSumHelper(nums []int, target int, start int) [][]int {
	left := start
	right := len(nums) - 1

	twoSum := make([][]int, 0)
	for left < right {
		sum := nums[left] + nums[right]
		if sum == target {
			twoSum = append(twoSum, []int{-target, nums[left], nums[right]})
			left++
			right--
			for left < right && nums[left] == nums[left-1] {
				left++
			}

		} else if sum < target {
			left++
		} else {
			right--
		}
	}
	return twoSum
}

func main() {
	fmt.Println(threeSum([]int{-1, 0, 1, 2, -1, -4}))
}
