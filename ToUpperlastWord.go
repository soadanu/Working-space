package main

import (
	"fmt"
	"strconv"
	"strings"
)

func pu(s []string) []string {
	for i := 1; i < len(s); i++ {
		if strings.HasPrefix(s[i], "(") && !strings.HasSuffix(s[i], ")") {
			mod := s[i] + " " + s[i+1]
			mod = strings.Trim(mod, "()")
			strings.Split(mod, ",")
			command := strings.Fields(mod)
			n, _ := strconv.ParseInt(command[1], 10, 64)
			s = append(s[:i], s[i+2:]...)
			for j := len(s) - int(n); j < len(s); {
				switch command[0] {
				case "up":
					s[j] = strings.ToUpper(s[j])
				case "cap":
					s[j] = strings.Title(s[j])
				case "low":
					s[j] = strings.ToLower(s[j])
				}
				j++
			}
		}
	}
	return s
}

func main() {
	fmt.Println(pu([]string{"this", "is", "fun", "(up", "2)"}))
	fmt.Println(pu([]string{"this", "is", "fun", "(cap", "2)"}))
	fmt.Println(pu([]string{"this", "is", "fun", "(low", "2)"}))
}
