package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// LC 271: https://leetcode.com/problems/encode-and-decode-strings/

func encode(strs []string) string {
	var b strings.Builder
	for _, str := range strs {
		fmt.Fprintf(&b, "%d:%s", len(str), str)
	}
	return b.String()
}

func decode(s string) []string {
	start := 0
	decodedArray := make([]string, 0)
	for start < len(s) {
		colon := start + strings.Index(s[start:], ":")
		n, err := strconv.Atoi(s[start:colon])

		if err != nil {
			fmt.Fprintf(os.Stderr, "Cannot convert to integer: %v", err)
			os.Exit(1)
		}

		wordStart := colon + 1
		wordEnd := wordStart + n
		decodedArray = append(decodedArray, s[wordStart:wordEnd])
		start = wordEnd
	}
	return decodedArray
}

func main() {
	fmt.Println(encode([]string{"neet", "code", "love", "you"}))
	fmt.Println(decode("4:neet4:code4:love3:you"))
}
