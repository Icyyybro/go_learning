package main

import (
    "container/list"
    "fmt"
)

func main() {
	// 创建链表
	l := list.New()

	// 添加元素
	l.PushBack(10)	// 尾部添加
	l.PushBack(20)
	l.PushFront(5)	// 链表头部添加元素5

	// 正序遍历链表
	for e := l.Front(); e != nil; e = e.Next() {
		fmt.Println(e.Value)
	}

	// 逆序遍历链表
	for e := l.Back(); e != nil; e = e.Prev() {
		fmt.Println(e.Value)
	}
	
	// 删除元素
	e := l.Front()         // 取第一个元素
	l.Remove(e)            // 删除元素

	// 获取长度
	fmt.Println(l.Len())
}