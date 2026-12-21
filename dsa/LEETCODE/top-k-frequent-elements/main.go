package main

import (
	"fmt"
	// "slices"
)

// type Freq struct {
// 	Val int 
// 	Count int
// }

func topKFrequent(nums []int, k int) []int {
	freqMap := make(map[int]int,0)
	for _, val:= range nums {
		freqMap[val]++
	}
	// fmt.Println(freqMap)
	// freqArray := make([]Freq,0)
	// for key, val := range freqMap {
	// 	freqArray = append(freqArray, Freq{Val: key, Count: val})
	// }

	// slices.SortFunc(freqArray, func(a, b Freq) int {
	// 	return b.Count - a.Count
	// })

	// ans:= make([]int,k)
	// for i:=0; i<k;i++ {
	// 	ans[i] = freqArray[i].Val
	// }
	// fmt.Println(freqArray)
	// return ans

	buckets := make([][]int, len(nums)+1)
	for key, val := range freqMap {
		buckets[val] = append(buckets[val], key)
	}

	ans:=make([]int, 0, len(nums))
	for i:=len(buckets)-1; i>=0; i-- {
		ans = append(ans, buckets[i]...)
		if len(ans) >= k {
			break
		}
	}

	return ans[:k]

}

func main() {
	fmt.Println(topKFrequent([]int{1, 1, 1, 2, 2, 3}, 2))
}