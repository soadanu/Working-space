package main

import (
	"fmt"
	"strings"
)

func LastWord(s []string) []string {
	for i := 1; i < len(s); i++ {
		if s[i] == "(up)" {
			s[i-1] = strings.ToUpper(s[i-1])
			s = append(s[:i], s[i+1:]...)
		}
	}
	return s
}

func main() {
	fmt.Println(LastWord([]string{"hello", "word", "(up)"}))
}
