package main

import "fmt"

type NumArray struct {
	// nums []int
	prefixSumArray []int
}

func Constructor(nums []int) NumArray {
	// prefixSum := 0
	prefixSumArray := make([]int, len(nums)+1)
	// prefixSumArray[0] = 0
	for ind, val := range nums {
		prefixSumArray[ind+1] = prefixSumArray[ind] + val
	}

	return NumArray{
		// nums: nums,
		prefixSumArray: prefixSumArray,
	}
}

func (this *NumArray) SumRange(left int, right int) int {
	// nums := this.nums
	// sum := 0
	// for i := left; i <= right; i++ {
	// 	sum += nums[i]
	// }
	// return sum
	return this.prefixSumArray[right+1] - this.prefixSumArray[left]
}

func main() {
	obj := Constructor([]int{1, 2, 3, 4})
	param_1 := obj.SumRange(0, 2)
	fmt.Println(param_1)
}