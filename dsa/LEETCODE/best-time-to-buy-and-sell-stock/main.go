package main

import (
	"fmt"
)

func maxProfit(prices []int) int {
	minSoFar := prices[0]
	ans:=0
	for i:=1; i<len(prices); i++ {
		maxProfitIfSoldToday := prices[i] - minSoFar
		ans = max(ans, maxProfitIfSoldToday)
		
		if prices[i] < minSoFar {
			minSoFar = prices[i]
		}
	}
	return ans
}

func main() {
	fmt.Println(maxProfit([]int{7,1,5,3,6,4}))
}