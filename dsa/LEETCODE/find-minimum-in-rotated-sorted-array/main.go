package main

import "fmt"

func findMin(nums []int) int {

	for j:=1; j<len(nums); j++ {
		if nums[j] < nums[j-1] {
			return nums[j]
		}
	}

	return nums[0]
}

func main() {
	arr := []int{4,5,0,1,2,3}

	res := findMin(arr)

	fmt.Println("Min element is", res)
}