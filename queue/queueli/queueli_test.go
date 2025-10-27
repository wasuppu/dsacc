package queueli

import (
	"fmt"
	"testing"
)

func TestQueue(t *testing.T) {

	q := New[int]()

	for i := range 10 {
		q.Enqueue(i)
	}

	for !q.IsEmpty() {
		if v, ok := q.Front(); ok {
			fmt.Printf("%v\n", v)
		}
		q.Dequeue()
	}

	for i := range 10 {
		q.Enqueue(i)
	}

	for !q.IsEmpty() {
		if v, ok := q.Front(); ok {
			fmt.Printf("%v\n", v)
		}
		q.Dequeue()
	}

	q.MakeEmpty()
}
