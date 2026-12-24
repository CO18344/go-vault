package main

import (
	"fmt"
	"strconv"
	"strings"
)

func encode(strs []string) string {
	var encodedString strings.Builder

	for _, data := range strs {
		fmt.Fprintf(&encodedString, "%d:%s", len(data), data)
	}

	return encodedString.String()
}

func decode(s string) []string {
	decodedList := make([]string, 0)

	for len(s) > 0 {
		idx:= strings.Index(s, ":")
		if idx == -1 {
			break
		}

		n, _ := strconv.Atoi(s[:idx])
		decodedList = append(decodedList, s[idx+1: idx+1+n])

		s = s[idx+1+n: ]
	}
	return decodedList
}

func main() {
	// input:= []string{"lint","code","love","you"}
	input:= []string{"héllo","世界","🙂"}
	fmt.Println(encode(input))
	fmt.Println(decode(encode(input)))
}