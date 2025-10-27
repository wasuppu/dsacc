package queueli

import (
	"fmt"
	"strings"
)

type Node[T comparable] struct {
	Val  T
	next *Node[T]
}

func (l *Node[T]) Next() *Node[T] {
	return l.next
}

func (l *Node[T]) String() string {
	var buf strings.Builder

	buf.WriteString(fmt.Sprintf("[%v]", l.Val))

	if l.next != nil {
		buf.WriteString(fmt.Sprintf(" -> %v", l.next.Val))
	}

	return buf.String()
}

type Queueli[T comparable] struct {
	front *Node[T]
	rear  *Node[T]
	size  int
}

func (q *Queueli[T]) IsEmpty() bool {
	return q.size == 0
}

func New[T comparable](values ...T) *Queueli[T] {
	s := &Queueli[T]{}
	s.MakeEmpty()

	for _, v := range values {
		s.Enqueue(v)
	}

	return s
}

func (q *Queueli[T]) MakeEmpty() {
	for !q.IsEmpty() {
		q.Dequeue()
	}
}

func (q *Queueli[T]) Front() (T, bool) {
	if !q.IsEmpty() {
		return q.front.Val, true
	}
	var t T
	return t, false
}

func (q *Queueli[T]) Dequeue() (T, bool) {
	if q.IsEmpty() {
		var t T
		return t, false
	} else {
		front, ok := q.Front()
		q.size--
		q.front = q.front.next
		return front, ok
	}
}

func (q *Queueli[T]) Enqueue(x T) {
	n := &Node[T]{x, nil}
	if q.IsEmpty() {
		q.rear = n
		q.front = n
	} else {
		q.rear.next = n
		q.rear = n
	}
	q.size++
}
