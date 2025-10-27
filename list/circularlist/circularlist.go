package circularlist

import (
	"fmt"
	"strings"
)

type Node[T comparable] struct {
	Val        T
	prev, next *Node[T]
}

func (n *Node[T]) Prev() *Node[T] {
	return n.prev
}

func (n *Node[T]) Next() *Node[T] {
	return n.next
}

func (n *Node[T]) String() string {
	var buf strings.Builder

	if n.prev != nil {
		buf.WriteString(fmt.Sprintf("%v <- ", n.prev.Val))
	}

	buf.WriteString(fmt.Sprintf("[%v]", n.Val))

	if n.next != nil {
		buf.WriteString(fmt.Sprintf(" -> %v", n.next.Val))
	}

	return buf.String()
}

type Position[T comparable] = Node[T]

type CircularList[T comparable] Node[T]

func New[T comparable](values ...T) *CircularList[T] {
	l := &CircularList[T]{}
	p := l.Header()
	p.prev = p
	p.next = p

	for _, v := range values {
		l.Insert(v, p)
		p = p.Next()
	}

	return l
}

func (l *CircularList[T]) MakeEmpty() {
	l.DeleteList()

	p := l.Header()
	p.prev = p
	p.next = p
}

func (l *CircularList[T]) IsEmpty() bool {
	return l.next == l.Header() && l.prev == l.Header()
}

func (l *CircularList[T]) IsLast(p *Position[T]) bool {
	return p.next == l.Header()
}

func (l *CircularList[T]) Find(x T) *Position[T] {
	p := l.next
	for !l.IsLast(p) && p.Val != x {
		p = p.next
	}

	if p.Val != x {
		return nil
	} else {
		return p
	}
}

func (l *CircularList[T]) FindPrevious(x T) *Position[T] {
	p := l.Header()
	for !l.IsLast(p.next) && p.next.Val != x {
		p = p.next
	}

	if p.next == l.Header() || p.next.Val != x {
		return nil
	}

	return p
}

func (l *CircularList[T]) Insert(x T, p *Position[T]) {
	if p == nil {
		return
	}
	e := &Node[T]{Val: x, prev: p, next: p.next}
	if l.IsEmpty() {
		p.next = e
		p.prev = e
	} else {
		p.next.prev = e
		p.next = e
	}
}

func (l *CircularList[T]) Delete(x T) {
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

func (l *CircularList[T]) DeleteList() {
	h := l.Header()
	p := l.next
	l.next = nil

	for p != nil {
		if p.next != h {
			t := p.next
			p = nil
			p = t
		} else {
			p = nil
		}
	}
	l.prev = h
	l.next = h
}

func (l *CircularList[T]) Header() *Position[T] {
	return (*Position[T])(l)
}

func (l *CircularList[T]) First() *Position[T] {
	return l.next
}

func (l *CircularList[T]) String() string {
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
