package main

import "fmt"

func isAnagram(s string, t string) bool {
	frqMap1 := make(map[int]int, 26)
	frqMap2 := make(map[int]int, 26)

	for i:=0; i<len(s); i++{
		frqMap1[int(rune(s[i]) - 97)]++
	}

	for i:=0; i<len(t); i++{
		frqMap2[int(rune(t[i]) - 97)]++
	}

	for i:=0; i<26; i++ {
		if frqMap1[i] != frqMap2[i] {
			return false
		}
	}
	return true
}

func isAnagramV2(s string, t string) bool {
	var frqMap1, frqMap2 [26]int

	for i:=0; i<len(s); i++{
		frqMap1[s[i] - 'a']++
	}

	for i:=0; i<len(t); i++{
		frqMap2[t[i] - 'a']++
	}

	return frqMap1 == frqMap2
}

func main() {
	fmt.Println(isAnagram("anagram", "nagaramq"))
}