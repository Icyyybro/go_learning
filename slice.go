package main

import "fmt"

func main() {
	var a []int
	a = append(a, 1)
	a = append(a, []int{1,2,3}...)
	fmt.Printf("%d", len(a))
}