package main 

import "testing"

func TestValidAnagram(t *testing.T) {
	tests := []struct{
		name string
		first_string string 
		second_string string
		isanagram bool
	}{
		{"first empty second non empty", "", "abc", false},
		{"first non empty second empty", "abc", "", false},
		{"both empty", "","", true},
		{"both non empty anagrams", "abc","bca", true},
		{"both non empty non anagrams", "abc","xbca", false},
	}

	impls := []struct {
		name string
		fn func(string, string) bool
	}{
		{"map", isAnagram},
		{"array", isAnagramV2},
	}
	
	for _, impl := range impls {
		for _, tt := range tests {
			t.Run(impl.name + "/" + tt.name, func(t *testing.T){
				if isAnagramResult := impl.fn(tt.first_string, tt.second_string); isAnagramResult != tt.isanagram {
					t.Errorf("isAnagram(%v, %v) = %v, want = %v", tt.first_string, tt.second_string, isAnagramResult, tt.isanagram)
				} 
			})
		}
	}
}