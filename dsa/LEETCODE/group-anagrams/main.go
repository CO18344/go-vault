package main

import "fmt"

func groupAnagrams(strs []string) [][]string {
	seen := make(map[[26]int][]string, len(strs))
	for _, str := range strs {
		var freqmap [26]int
		for i:=0; i<len(str);i++{
			freqmap[str[i] - 'a']++
		}
		seen[freqmap] = append(seen[freqmap], str)
	}
	groups := make([][]string, 0, len(seen))
	for _, val := range seen {
		groups = append(groups, val)
	}

	return groups
}

func main() {
	groups := groupAnagrams([]string{"eat", "tea", "tan", "ate", "nat", "bat"})
	fmt.Println(groups)
}