package main

import (
	"slices"
	"testing"
	"reflect"
)

func TestGroupAnagrams(t *testing.T) {
	tests := []struct{
		name string 
		strs []string
		anagramGroups [][]string 
	}{
		{"single empty string", []string{""}, [][]string{{""}}},
		{"single element in input list", []string{"a"}, [][]string{{"a"}}},
		{"no anagrams", []string{"abc","xyz","uvw"}, [][]string{{"abc"},{"uvw"},{"xyz"}}},
		{
			"anagrams", []string{"eat", "tea", "tan", "ate", "nat", "bat"}, [][]string{{"ate","eat","tea"},{"bat"},{"nat","tan"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T){
			if ans := groupAnagrams(tt.strs); !reflect.DeepEqual(normalize(ans), tt.anagramGroups){
				t.Errorf("groupAnagram(%v) = %v, wanted = %v", tt.strs, ans, tt.anagramGroups)
			}
		})
	}
}

func normalize(groups [][]string) [][]string {
	for _, group := range groups {
		slices.Sort(group)
	}

	slices.SortFunc(groups, func (a, b []string) int{
		return slices.Compare(a, b)
	})

	return groups
}