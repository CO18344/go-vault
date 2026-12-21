package main

import (
	// "reflect"
	"slices"
	"testing"
)

func TestTopKFrequentElements(t *testing.T) {
	tests:= []struct{
		name string 
		nums []int 
		k int 
		want []int
	}{
		{"normal case", []int{1,1,1,2,2,3}, 2, []int{1,2}},
		{"single element", []int{1}, 1, []int{1}},
		{"with negative numbers", []int{-1,-1,2}, 1, []int{-1}},
		{"same no. of top values", []int{4,4,5,5,6}, 2, []int{4,5}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got:=topKFrequent(tt.nums, tt.k)
			slices.Sort(got)
			if !slices.Equal(got,tt.want) {
				t.Errorf("topKFrequent(%v,%v)=%v, wanted=%v", tt.nums, tt.k, got, tt.want)
			}
		})
	}
}