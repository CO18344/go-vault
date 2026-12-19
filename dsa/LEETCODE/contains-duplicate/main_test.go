package main 

import "testing"

func TestContainsDuplicate(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want bool
	}{
		{"empty", []int{}, false},
		{"no dup", []int{1,2,3,4}, false},
		{"dup", []int{1,2,3,1}, true},
	}

	for _, fn := range []func([]int) bool {containsDuplicate, containsDuplicateV2} {
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T){
				if got := fn(tt.nums); got != tt.want {
					t.Errorf("containsDuplicate(%v) = %v, want %v", tt.nums, got, tt.want)
				} 
			})
		}
	}
}