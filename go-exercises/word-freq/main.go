package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"
	"unicode"
)

type WordCount struct {
	Word  string
	Count int
}

func countWords(text string) map[string]int {
	// wordCountMap := make(map[string]int, 0)
	// word := ""
	// for _, ch := range text {
	// 	if isLetter(ch) {
	// 		word += string(ch)
	// 	} else {
	// 		wordCountMap[strings.ToLower(word)]++
	// 		word = ""
	// 	}
	// }

	// if len(word) > 0 {
	// 	wordCountMap[strings.ToLower(word)]++
	// }

	// delete(wordCountMap, "")
	// return wordCountMap
	words := strings.FieldsFunc(strings.ToLower(text), func(ch rune) bool {
		return !unicode.IsLetter(ch)
	})

	counts := make(map[string]int)

	for _, word := range words {
		counts[word]++
	}

	return counts
}

func topN(counts map[string]int, n int) []WordCount {
	if n < 0 {
		return []WordCount{}
	}
	wordCountArray := make([]WordCount, 0)

	for key, val := range counts {
		wordCountArray = append(wordCountArray, WordCount{Word: key, Count: val})
	}

	slices.SortFunc(wordCountArray, func(a, b WordCount) int {
		if a.Count != b.Count {
			// return b.Count - a.Count
			return cmp.Compare(b.Count, a.Count)
		}
		return strings.Compare(a.Word, b.Word)
	})
	n = min(n, len(wordCountArray))
	return wordCountArray[:n]
}

func format(items []WordCount) string {
	// ans:=""
	var b strings.Builder
	for _, val := range items {
		// ans += fmt.Sprintf("%s: %d\n",val.Word, val.Count)
		fmt.Fprintf(&b, "%s: %d\n", val.Word, val.Count)
	}
	// return ans[:len(ans)-1]
	return b.String()
}

// func isLetter(ch rune) bool {
// 	return (ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z')
// }

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: go run . <file>")
		os.Exit(1)
	}

	filename := os.Args[1]
	data, err := os.ReadFile(filename)

	if err != nil {
		fmt.Fprintln(os.Stderr, "Error reading file:", err)
		os.Exit(1)
	}
	countWordsMap := countWords(string(data))
	wordCountArr := topN(countWordsMap, 5)
	ans := format(wordCountArr)
	fmt.Print(ans)
}
