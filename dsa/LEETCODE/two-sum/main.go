package main

import (
	"fmt"
	"slices"
)

func twoSum(nums []int, target int) []int {
	// reverse map
	m := map[int]int{}
	for i:=0; i<len(nums); i++ {
		m[nums[i]] = i
	}

	for i:=0; i<len(nums); i++ {
		curr := nums[i]
		reqd := target - curr

		value, exists := m[reqd]

		if exists && value != i {
			return []int{i, value}
		}
	}

	return []int{}
}



type Num struct {
	value int 
	index int
}

func twoSumV2(nums []int, target int) []int {
	array := []Num{}
	for i:=0; i<len(nums); i++{
		array = append(array, Num{value: nums[i], index: i})
	}

	slices.SortFunc(array, func(a Num, b Num) int{
		return a.value - b.value
	})

	min := 0
	max := len(nums) - 1

	for min < max {
		if array[min].value + array[max].value == target {
			return []int{array[min].index, array[max].index} 
		}
		reqd := target - array[min].value
		
		if reqd > array[max].value {
			// discard min 
			min++;
		}else{
			// discard max
			max--;
		}
	}

	return []int{}
}


func main(){
	nums := []int{11, 15, 2, 7}
	target := 9
	ans := twoSum(nums, target)
	fmt.Println(ans)

	ansV2 := twoSumV2(nums, target)
	fmt.Println(ansV2)
}
