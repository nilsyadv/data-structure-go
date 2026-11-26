// Stack is LIFO (Last In First Out) data structure implementation in Go.
// It provides basic operations like Push, Pop, Peek, IsEmpty, and Size.

package main

import "fmt"

type Stack struct {
	items []int
}

func main() {
	s := Stack{}
	s.Push(1)
	s.Push(2)
	s.Push(3)

	fmt.Println("Stack after pushing 1, 2, 3:", s)

	top, _ := s.Pop()
	fmt.Println("Popped element:", top)
	fmt.Println("Stack after popping:", s)

	top, _ = s.Peek()
	fmt.Println("Top element after peek:", top)
	fmt.Println("Stack after peek:", s)
}

// Push adds an element to the top of the stack.
func (s *Stack) Push(value int) {
	s.items = append(s.items, value)
}

// Pop removes and returns the top element of the stack. It returns false if the stack is empty.
func (s *Stack) Pop() (int, bool) {
	if len(s.items) == 0 {
		return 0, false
	}
	value := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return value, true
}

// Peek returns the top element of the stack without removing it.
func (s *Stack) Peek() (int, bool) {
	if len(s.items) == 0 {
		return 0, false
	}
	return s.items[len(s.items)-1], true
}

// IsEmpty checks if the stack is empty.
func (s *Stack) IsEmpty() bool {
	return len(s.items) == 0
}

// Size returns the number of elements in the stack.
func (s *Stack) Size() int {
	return len(s.items)
}
