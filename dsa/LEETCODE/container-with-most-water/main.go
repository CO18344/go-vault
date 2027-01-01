package main

import "fmt"

func maxArea(height []int) int {
	left := 0
	right := len(height) - 1

	maxArea := 0
	for left < right {
		area := (right - left) * min(height[left], height[right])
		maxArea = max(area, maxArea)

		if height[left] < height[right] {
			left++
		} else {
			right--
		}
	}

	return maxArea
}

func main() {
	fmt.Println(maxArea([]int{1, 1}))

}
