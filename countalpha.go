package main

import "fmt"

func CountAlpha(s string) int {
	store := 0
	for _, pink := range s {
		if pink >= 'a' && pink <= 'z' || pink >= 'A' && pink <= 'Z' {
			store++
		}
	}
	return store
}
func main() {
	fmt.Println(CountAlpha("Hello world"))
	fmt.Println(CountAlpha("H e l l o"))
	fmt.Println(CountAlpha("H1e2l3l4o"))
}
