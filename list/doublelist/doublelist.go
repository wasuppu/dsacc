package doublelist

import (
	"fmt"
	"strings"
)

type Node[T comparable] struct {
	Val        T
	prev, next *Node[T]
}

func (l *Node[T]) Prev() *Node[T] {
	return l.prev
}

func (l *Node[T]) Next() *Node[T] {
	return l.next
}

func (l *Node[T]) String() string {
	var buf strings.Builder

	if l.prev != nil {
		buf.WriteString(fmt.Sprintf("%v <- ", l.prev.Val))
	}

	buf.WriteString(fmt.Sprintf("[%v]", l.Val))

	if l.next != nil {
		buf.WriteString(fmt.Sprintf(" -> %v", l.next.Val))
	}

	return buf.String()
}

type Position[T comparable] = Node[T]

type DoubleList[T comparable] Node[T]

func New[T comparable](values ...T) *DoubleList[T] {
	l := &DoubleList[T]{}
	p := l.Header()

	for _, v := range values {
		l.Insert(v, p)
		p = p.Next()
	}

	return l
}

func (l *DoubleList[T]) MakeEmpty() {
	l.DeleteList()
	l.next = nil
}

func (l *DoubleList[T]) IsEmpty() bool {
	return l.next == nil
}

func (l *DoubleList[T]) IsLast(p *Position[T]) bool {
	return p.next == nil
}

func (l *DoubleList[T]) Find(x T) *Node[T] {
	p := l.next
	for p != nil && p.Val != x {
		p = p.next
	}
	return p
}

func (l *DoubleList[T]) FindPrevious(x T) *Position[T] {
	p := l.Header()
	for p.next != nil && p.next.Val != x {
		p = p.next
	}

	if p.next == nil || p.next.Val != x {
		return nil
	}

	return p
}

func (l *DoubleList[T]) Insert(x T, p *Position[T]) {
	if p == nil {
		return
	}
	e := &Node[T]{Val: x, prev: p, next: p.next}
	if p.next != nil {
		p.next.prev = e
	}
	p.next = e
}

func (l *DoubleList[T]) Delete(x T) {
	p := l.FindPrevious(x)

	if p == nil {
		return
	}

	if !l.IsLast(p) {
		t := p.next
		if t.next != nil {
			t.next.prev = p
		}
		p.next = t.next
		t = nil
	}
}

func (l *DoubleList[T]) DeleteList() {
	p := l.next
	l.next = nil
	for p != nil {
		t := p.next
		p = nil
		p = t
	}
}

func (l *DoubleList[T]) Header() *Position[T] {
	return (*Position[T])(l)
}

func (l *DoubleList[T]) First() *Position[T] {
	return l.next
}

func (l *DoubleList[T]) String() string {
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
