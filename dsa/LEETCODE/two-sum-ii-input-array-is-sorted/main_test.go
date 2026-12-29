package main

import (
	"slices"
	"testing"
)

func TestTwoSum(t *testing.T) {
	tests := []struct {
		name     string
		numbers  []int
		target   int
		expected []int
	}{
		{"basic", []int{2, 7, 11, 15}, 9, []int{1, 2}},
		{"not 3+3 with same element", []int{2, 3, 4}, 6, []int{1, 3}},
		{"negatives, len 2", []int{-1, 0}, -1, []int{1, 2}},
		{"duplicates", []int{1, 3, 3, 8}, 6, []int{2, 3}},
		{"both pointers move", []int{1, 2, 5, 9, 10}, 14, []int{3, 4}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if ans := twoSum(tt.numbers, tt.target); !slices.Equal(ans, tt.expected) {
				t.Errorf("twoSum(%v, %v)=%v, wanted=%v", tt.numbers, tt.target, ans, tt.expected)
			}
		})
	}
}
