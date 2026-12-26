package main

import (
	"slices"
	"testing"
)

func TestProductExceptSelf(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want []int
	}{
		{"leetcode example 1", []int{1, 2, 3, 4}, []int{24, 12, 8, 6}},
		{"1 zero case", []int{-1, 1, 0, -3, 3}, []int{0, 0, 9, 0, 0}},
		{"2 zeros case", []int{0, 1, 0, -3, 3}, []int{0, 0, 0, 0, 0}},
		{"all negatives", []int{-2, -8, -3, -4, -2}, []int{192, 48, 128, 96, 192}},
		{"2 elements case", []int{4, 3}, []int{3, 4}},
	}

	impls := []struct {
		name string
		fn   func([]int) []int
	}{
		{"normal", productExceptSelf},
		{"spaceoptimized", productExceptSelfV2},
	}

	for _, impl := range impls {
		for _, tt := range tests {
			t.Run(tt.name+"/"+impl.name, func(t *testing.T) {
				if ans := impl.fn(tt.nums); !slices.Equal(ans, tt.want) {
					t.Errorf("productExceptSelf(%v)=%v, wanted = %v", tt.nums, ans, tt.want)
				}
			})
		}
	}

}
