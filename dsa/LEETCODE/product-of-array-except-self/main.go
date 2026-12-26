package main

import "fmt"

func productExceptSelf(nums []int) []int {
	prefixProd := make([]int, len(nums)+1)
	suffixProd := make([]int, len(nums)+1)

	prefixProd[0] = 1
	suffixProd[len(nums)] = 1

	for ind, val := range nums {
		prefixProd[ind+1] = prefixProd[ind] * val
		suffixProd[len(nums)-ind-1] = suffixProd[len(nums)-ind] * nums[len(nums)-1-ind]
	}

	prodExceptSelfArray := make([]int, len(nums))
	for i := 1; i <= len(nums); i++ {
		prodExceptSelfArray[i-1] = prefixProd[i-1] * suffixProd[i]
	}

	return prodExceptSelfArray
}

func productExceptSelfV2(nums []int) []int {
	prefixProd := make([]int, len(nums)+1)

	prefixProd[0] = 1
	suffix := 1

	for ind, val := range nums {
		prefixProd[ind+1] = prefixProd[ind] * val
	}

	for i := len(nums) - 1; i >= 0; i-- {
		prefixProd[i+1] = prefixProd[i] * suffix
		suffix = suffix * nums[i]
	}

	return prefixProd[1:]
}

func main() {
	// fmt.Println(productExceptSelf([]int{1,2,3,4}))
	fmt.Println(productExceptSelfV2([]int{-1, 1, 0, -3, 3}))
}
