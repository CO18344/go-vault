package goutils

import (
	"slices"
	"strconv"
	"testing"
)

func TestFilter(t *testing.T) {
	got := Filter([]int{1, 2, 3, 4}, func(n int) bool { return n%2 == 0 })
	want := []int{2, 4}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}

	// all match
	got = Filter([]int{1, 2, 3, 4}, func(n int) bool { return n < 5 })
	want = []int{1, 2, 3, 4}
	if !slices.Equal(got, want) {
		t.Errorf("all match: got %v, want %v", got, want)
	}

	words := Filter([]string{"go", "rust", "c"}, func(s string) bool { return len(s) <= 2 })
	wantWords := []string{"go", "c"}
	if !slices.Equal(words, wantWords) {
		t.Errorf("got %v, want %v", words, wantWords)
	}

	// no match
	words = Filter([]string{"go", "rust", "c"}, func(s string) bool { return len(s) > 4 })
	wantWords = []string{}
	if !slices.Equal(words, wantWords) {
		t.Errorf("no match: got %v, want %v", words, wantWords)
	}
}

func TestMap(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		fn       func(int) int
		expected []int
	}{
		{"int -> int (non empty input)", []int{1, 2, 3}, func(n int) int { return n * 2 }, []int{2, 4, 6}},
		{"int -> int (empty input)", []int{}, func(n int) int { return n * 2 }, []int{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if ans := Map(tt.input, tt.fn); !slices.Equal(tt.expected, ans) {
				t.Errorf("Map(%v,%T)=%v, wanted=%v", tt.input, tt.fn, ans, tt.expected)
			}
		})
	}

	got := Map([]int{1, 2, 3}, func(n int) string { return strconv.Itoa(n) })
	wanted := []string{"1", "2", "3"}
	if !slices.Equal(got, wanted) {
		t.Errorf("int -> string (non empty input): got %v, want %v", got, wanted)
	}

}

func TestKeys(t *testing.T) {
	got := Keys(map[string]int{"b": 2, "a": 1})
	slices.Sort(got) // map order is random
	want := []string{"a", "b"}
	if !slices.Equal(got, want) {
		t.Errorf("string keys: got %v, want %v", got, want)
	}

	gotInts := Keys(map[int]bool{3: true, 1: false})
	slices.Sort(gotInts) // map order is random
	wantInts := []int{1, 3}
	if !slices.Equal(gotInts, wantInts) {
		t.Errorf("Int keys: got %v, want %v", gotInts, wantInts)
	}

	got = Keys(map[string]int{})
	want = []string{}
	if !slices.Equal(got, want) {
		t.Errorf("empty map string keys: got %v, want %v", got, want)
	}
}
