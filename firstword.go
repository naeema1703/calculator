package main

import "fmt"

func Firstword(s string) string {
	i := 0
	for i < len(s) && s[i] == '' {
		i++
	}
	start := 0
	for i < len(s) && s[i] != 
		i++
	}
	return s[start:c] + "\n"
}

func main() {
    fmt.Print(piscine.FirstWord("hello there"))
    fmt.Print(piscine.FirstWord(""))
    fmt.Print(piscine.FirstWord("hello   .........  bye"))
}
