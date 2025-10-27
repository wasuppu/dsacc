package stackli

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

type Stackli[T comparable] struct {
	*Node[T]
	Size int
}

func (s *Stackli[T]) IsEmpty() bool {
	return s.next == nil
}

func New[T comparable](values ...T) *Stackli[T] {
	s := &Stackli[T]{Node: &Node[T]{}}

	for _, v := range values {
		s.Push(v)
	}

	return s
}

func (s *Stackli[T]) MakeEmpty() {
	for !s.IsEmpty() {
		s.Pop()
	}
}

func (s *Stackli[T]) Push(x T) {
	n := &Node[T]{x, s.next}
	s.next = n
	s.Size++
}

func (s *Stackli[T]) Top() (T, bool) {
	if !s.IsEmpty() {
		return s.next.Val, true
	}

	var t T
	return t, false
}

func (s *Stackli[T]) Pop() (T, bool) {
	if s.IsEmpty() {
		var t T
		return t, false
	}
	s.Size--
	val := s.next.Val
	s.next = s.next.next
	return val, true

}
