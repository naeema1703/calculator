package main

import "fmt"

func CountChar(str string, c rune) int {
	store := 0
	for _, um := range str {
		if um == c {
			store++
		}
	}
	return store
}

func main() {
	fmt.Println(CountChar("Hello World", 'l'))
	fmt.Println(CountChar("5  balloons", 5))
	fmt.Println(CountChar("   ", ' '))
	fmt.Println(CountChar("The 7 deadly sins", '7'))
}
