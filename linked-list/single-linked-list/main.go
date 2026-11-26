package main

import "fmt"

// linked-list is a data structure that consists of a sequence of elements,
// where each element points to the next one. It provides basic operations
// like AddToEnd, RemoveFromFront, PeekFront, IsEmpty, and Size.
type Node struct {
	data int
	next *Node
}

type LinkedList struct {
	head *Node
	tail *Node
	size int
}

func main() {
	ll := LinkedList{}
	ll.AddToEnd(1)
	ll.AddToEnd(2)
	ll.AddToEnd(3)

	fmt.Println("Size after adding 1, 2, 3:", ll.Size())

	front, _ := ll.RemoveFromFront()
	fmt.Println("Removed element:", front)
	fmt.Println("Size after removing:", ll.Size())

	front, _ = ll.PeekFront()
	fmt.Println("Front element after peek:", front)
	fmt.Println("Is empty:", ll.IsEmpty())
}

func (ll *LinkedList) AddToEnd(data int) {
	newNode := &Node{data: data}
	if ll.head == nil {
		ll.head = newNode
		ll.tail = newNode
	} else {
		ll.tail.next = newNode
		ll.tail = newNode
	}
	ll.size++
}

func (ll *LinkedList) RemoveFromFront() (int, bool) {
	if ll.head == nil {
		return 0, false
	}
	data := ll.head.data
	ll.head = ll.head.next
	if ll.head == nil {
		ll.tail = nil
	}
	ll.size--
	return data, true
}

func (ll *LinkedList) PeekFront() (int, bool) {
	if ll.head == nil {
		return 0, false
	}
	return ll.head.data, true
}

func (ll *LinkedList) IsEmpty() bool {
	return ll.size == 0
}

func (ll *LinkedList) Size() int {
	return ll.size
}
