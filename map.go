package main

import "fmt"

func main() {
	var m map[string]int
	m = make(map[string]int)
	m["apple"] = 1
	m["banana"] = 2

	key := "juice"
	value, exist := m[key]
	if exist {
		fmt.Printf("%s 存在, 值为 %d\n", key, value)
	} else {
		fmt.Printf("%s 不存在\n", key)
	}
}
		