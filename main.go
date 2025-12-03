package main

import "fmt"

func CountAlpha(s string) int {
	count := 0
	for _, alpha := range s {
		if alpha >= 'a' && alpha <= 'z' || alpha >= 'A' && alpha <= 'Z' {
			count++
		}
	}
	return count
}

func main() {
	fmt.Println(CountAlpha("Hello world"))
	fmt.Println(CountAlpha("H e l l o"))
	fmt.Println(CountAlpha("H1e2l3l4o"))
}
