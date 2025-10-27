package linkedlist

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

type Position[T comparable] = Node[T]

type LinkedList[T comparable] Node[T]

func New[T comparable](values ...T) *LinkedList[T] {
	l := &LinkedList[T]{}
	p := l.Header()

	for _, v := range values {
		l.Insert(v, p)
		p = p.Next()
	}

	return l
}

func (l *LinkedList[T]) MakeEmpty() {
	l.DeleteList()
	l.next = nil
}

func (l *LinkedList[T]) IsEmpty() bool {
	return l.next == nil
}

func (l *LinkedList[T]) IsLast(p *Position[T]) bool {
	return p.next == nil
}

func (l *LinkedList[T]) Find(x T) *Position[T] {
	p := l.next
	for p != nil && p.Val != x {
		p = p.next
	}
	return p
}

func (l *LinkedList[T]) FindPrevious(x T) *Position[T] {
	p := l.Header()
	for p.next != nil && p.next.Val != x {
		p = p.next
	}

	if p.next == nil || p.next.Val != x {
		return nil
	}

	return p
}

func (l *LinkedList[T]) Insert(x T, p *Position[T]) {
	if p == nil {
		return
	}
	e := &Node[T]{x, p.next}
	p.next = e
}

func (l *LinkedList[T]) Delete(x T) {
	p := l.FindPrevious(x)

	if p == nil {
		return
	}

	if !l.IsLast(p) {
		t := p.next
		p.next = t.next
		t = nil
	}
}

func (l *LinkedList[T]) DeleteList() {
	p := l.next
	l.next = nil
	for p != nil {
		t := p.next
		p = nil
		p = t
	}
}

func (l *LinkedList[T]) Header() *Position[T] {
	return (*Position[T])(l)
}

func (l *LinkedList[T]) First() *Position[T] {
	return l.next
}

func (l *LinkedList[T]) String() string {
	var buf strings.Builder
	p := l.Header()
	buf.WriteRune('[')

	if !l.IsEmpty() {
		for {
			p = p.Next()
			buf.WriteString(fmt.Sprintf("%v", p.Val))
			if !l.IsLast(p) {
				buf.WriteRune(' ')
			} else {
				break
			}
		}
	}

	buf.WriteRune(']')
	return buf.String()
}
