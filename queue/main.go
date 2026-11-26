// queue is FIFO (First In First Out) data structure implementation in Go.
// It provides basic operations like Enqueue, Dequeue, Peek, IsEmpty, and Size.

package main

import "fmt"

type Queue struct {
	items []int
}

func main() {
	q := Queue{}
	q.Enqueue(1)
	q.Enqueue(2)
	q.Enqueue(3)

	fmt.Println("Queue after enqueueing 1, 2, 3:", q)

	front, _ := q.Dequeue()
	fmt.Println("Dequeued element:", front)
	fmt.Println("Queue after dequeueing:", q)

	front, _ = q.Peek()
	fmt.Println("Front element after peek:", front)
	fmt.Println("Queue after peek:", q)
}

// Enqueue adds an element to the end of the queue.
func (q *Queue) Enqueue(value int) {
	q.items = append(q.items, value)
}

// Dequeue removes and returns the front element of the queue. It returns false if the queue is empty.
func (q *Queue) Dequeue() (int, bool) {
	if len(q.items) == 0 {
		return 0, false
	}
	value := q.items[0]
	q.items = q.items[1:]
	return value, true
}

// Peek returns the front element of the queue without removing it.
func (q *Queue) Peek() (int, bool) {
	if len(q.items) == 0 {
		return 0, false
	}
	return q.items[0], true
}

// IsEmpty checks if the queue is empty.
func (q *Queue) IsEmpty() bool {
	return len(q.items) == 0
}

// Size returns the number of elements in the queue.
func (q *Queue) Size() int {
	return len(q.items)
}
