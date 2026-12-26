package main

import (
	"maps"
	"slices"
	"testing"
	// "strings"
)

func TestCountWords(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		expected map[string]int
	}{
		{"empty string", "", map[string]int{}},
		{"no letters", "123 !!!", map[string]int{}},
		{"example 1", "go fast, go slow", map[string]int{"go": 2, "fast": 1, "slow": 1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if actual := countWords(tt.text); !maps.Equal(actual, tt.expected) {
				t.Errorf("countWords(%v)=%v, wanted=%v", tt.text, actual, tt.expected)
			}
		})
	}
}

func TestTopN(t *testing.T) {
	tests := []struct {
		name     string
		counts   map[string]int
		n        int
		expected []WordCount
	}{
		{"two words with same count", map[string]int{"to": 2, "is": 2, "are": 1}, 2, []WordCount{{Word: "is", Count: 2}, {Word: "to", Count: 2}}},
		{"n > number of words", map[string]int{"to": 2, "is": 2, "are": 1}, 6, []WordCount{{Word: "is", Count: 2}, {Word: "to", Count: 2}, {Word: "are", Count: 1}}},
		{"n = 0", map[string]int{"to": 2, "is": 2, "are": 1}, 0, []WordCount{}},
		{"n < 0", map[string]int{"to": 2, "is": 2, "are": 1}, -2, []WordCount{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if actual := topN(tt.counts, tt.n); !slices.Equal(actual, tt.expected) {
				t.Errorf("topN(%v,%v)=%v, wanted=%v", tt.counts, tt.n, actual, tt.expected)
			}
		})
	}
}

func TestFormat(t *testing.T) {
	tests := []struct {
		name     string
		items    []WordCount
		expected string
	}{
		{"no items", []WordCount{}, ""},
		{"2 items", []WordCount{{Word: "is", Count: 2}, {Word: "to", Count: 2}}, "is: 2\nto: 2\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if actual := format(tt.items); actual != tt.expected {
				t.Errorf("format(%v)=%v, wanted=%v", tt.items, actual, tt.expected)
			}
		})
	}
}
