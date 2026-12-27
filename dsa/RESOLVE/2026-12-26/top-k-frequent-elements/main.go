package main

import "fmt"

// LC 347: https://leetcode.com/problems/top-k-frequent-elements/

func topKFrequent(nums []int, k int) []int {
	countMap := make(map[int]int, len(nums))
	for _, val := range nums {
		countMap[val]++
	}

	buckets := make([][]int, len(nums)+1)
	for key, val := range countMap {
		buckets[val] = append(buckets[val], key)
	}

	ans := make([]int, 0, len(nums))
	for i := len(buckets) - 1; i >= 0; i-- {
		ans = append(ans, buckets[i]...)
		if len(ans) > k {
			break
		}
	}
	return ans[:k]
}

func main() {
	fmt.Println(topKFrequent([]int{1, 1, 1, 2, 2, 3}, 2))
}
