package main 

import "testing"
func TestRangeSumQueryImmutable(t *testing.T) {
	type query struct {
		left, right int 
		want int
	}

	tests := []struct {
		name string 
		nums  []int 
		queries []query
	}{
		{
			name : "leetcode example",
			nums: []int{-2, 0, 3, -5, 2, -1},
			queries: []query{
				{0,2,1},
				{2,5,-1},
				{0,5,-3},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T){
			na := Constructor(tt.nums)
			for _, q := range tt.queries{
				if got := na.SumRange(q.left, q.right); got != q.want{
					t.Errorf("SumRange(%d, %d) = %d, want %d", q.left, q.right, got, q.want)
				}
			}
		})
	}
}