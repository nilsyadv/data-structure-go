package main

import "fmt"

// double-linked-list is a data structure that consists of a sequence of elements,
// where each element points to both the previous and next one. It provides basic operations
// like AddToEnd, RemoveFromFront, PeekFront, IsEmpty, and Size.

type Node struct {
	data int
	prev *Node
	next *Node
}

type DoubleLinkedList struct {
	head *Node
	tail *Node
	size int
}

func main() {
	dll := DoubleLinkedList{}
	dll.AddToEnd(1)
	dll.AddToEnd(2)
	dll.AddToEnd(3)

	fmt.Println("Size after adding 1, 2, 3:", dll.Size())

	front, _ := dll.RemoveFromFront()
	fmt.Println("Removed element:", front)
	fmt.Println("Size after removing:", dll.Size())

	front, _ = dll.PeekFront()
	fmt.Println("Front element after peek:", front)
	fmt.Println("Is empty:", dll.IsEmpty())
}

func (dll *DoubleLinkedList) AddToEnd(data int) {
	newNode := &Node{data: data}
	if dll.head == nil {
		dll.head = newNode
		dll.tail = newNode
	} else {
		dll.tail.next = newNode
		newNode.prev = dll.tail
		dll.tail = newNode
	}
	dll.size++
}

func (dll *DoubleLinkedList) RemoveFromFront() (int, bool) {
	if dll.head == nil {
		return 0, false
	}

	data := dll.head.data
	dll.head = dll.head.next
	if dll.head != nil {
		dll.head.prev = nil
	} else {
		dll.tail = nil
	}
	dll.size--
	return data, true
}

func (dll *DoubleLinkedList) PeekFront() (int, bool) {
	if dll.head == nil {
		return 0, false
	}
	return dll.head.data, true
}

func (dll *DoubleLinkedList) IsEmpty() bool {
	return dll.size == 0
}

func (dll *DoubleLinkedList) Size() int {
	return dll.size
}
