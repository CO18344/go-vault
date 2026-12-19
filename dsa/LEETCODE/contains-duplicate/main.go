package main

import (
	"fmt"
	"slices"
)


func containsDuplicate(nums []int) bool {
	// var existenceTable map[int]bool;
	// existenceTable = make(map[int]bool)
	existenceTable := make(map[int]bool, len(nums))
	
	for _, item := range nums {
		if existenceTable[item] {
			return true
		}
		// else{
		// 	existenceTable[item] = true
		// }
		existenceTable[item] = true

	}
	return false
}

// Followup in O(1) space
func containsDuplicateV2(nums []int) bool {
	slices.Sort(nums)
	

	for i:=1; i<len(nums); i++ {
		if nums[i-1] == nums[i] {
			return true
		}
	}

	return false
}

func main() {
	fmt.Println(containsDuplicate([]int{1,2,3,4}))
}
