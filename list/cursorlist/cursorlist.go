package cursorlist

import (
	"fmt"
	"strings"
)

const SpaceSize = 100

type Node[T comparable] struct {
	Val  T
	next Position
	l    *CursorList[T]
}

func (n *Node[T]) String() string {
	var buf strings.Builder

	buf.WriteString(fmt.Sprintf("[%v]", n.Val))

	if n.next != 0 {
		buf.WriteString(fmt.Sprintf(" -> %v", n.l.Val(n.next)))
	}

	return buf.String()
}

type Position int

type CursorList[T comparable] struct {
	CursorSpace [SpaceSize]Node[T]
	Position
}

func New[T comparable](values ...T) *CursorList[T] {
	l := &CursorList[T]{}
	l.MakeEmpty()

	p := l.Header()
	for _, v := range values {
		l.Insert(v, p)
		p = l.Next(p)
	}

	return l
}

func (l *CursorList[T]) MakeEmpty() {
	l.InitializeCursorSpace()
	l.Position = l.CursorAlloc()
	if l.Position == 0 {
		panic("Out of memory!")
	}
	l.CursorSpace[l.Position].next = 0
}

func (l *CursorList[T]) IsEmpty() bool {
	return l.Next(l.Position) == 0
}

func (l *CursorList[T]) IsLast(p Position) bool {
	return l.Next(p) == 0
}

func (l *CursorList[T]) Find(x T) *Node[T] {
	p := l.Next(l.Position)
	for p != 0 && l.Val(p) != x {
		p = l.Next(p)
	}

	if l.Val(p) != x {
		return nil
	} else if p == 0 {
		return nil
	}

	n := l.Node(p)
	return &n
}

func (l *CursorList[T]) FindPrevious(x T) Position {
	p := l.Header()
	for l.Next(p) != 0 && l.Val(l.Next(p)) != x {
		p = l.Next(p)
	}

	if l.Next(p) == 0 || l.Val(l.Next(p)) != x {
		return -1
	}

	return p
}

func (l *CursorList[T]) Insert(x T, p Position) {
	t := l.CursorAlloc()
	if t == 0 {
		panic("Out of space!!!")
	}
	l.CursorSpace[t].Val = x
	l.CursorSpace[t].next = l.Next(p)
	l.CursorSpace[p].next = t
}

func (l *CursorList[T]) Delete(x T) {
	p := l.FindPrevious(x)

	if p == -1 {
		return
	}

	if !l.IsLast(p) {
		t := l.Next(p)
		l.CursorSpace[p].next = l.Next(t)
		l.CursorFree(t)
	}
}

func (l *CursorList[T]) DeleteList() {
	p := l.Next(l.Position)
	l.CursorSpace[l.Position].next = 0
	for p != 0 {
		t := l.Next(p)
		l.CursorFree(p)
		p = t
	}
}

func (l *CursorList[T]) Header() Position {
	return l.Position
}

func (l *CursorList[T]) First() Position {
	return l.Next(l.Position)
}

func (l *CursorList[T]) String() string {
	var buf strings.Builder
	p := l.Header()
	buf.WriteRune('[')

	if !l.IsEmpty() {
		for {
			p = l.Next(p)
			buf.WriteString(fmt.Sprintf("%v", l.Val(p)))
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

func (l *CursorList[T]) CursorAlloc() Position {
	p := l.CursorSpace[0].next
	l.CursorSpace[0].next = l.Next(p)
	return p
}

func (l *CursorList[T]) CursorFree(p Position) {
	l.CursorSpace[p].next = l.Next(0)
	l.CursorSpace[0].next = p
}

func (l *CursorList[T]) InitializeCursorSpace() {
	for i := range Position(SpaceSize) {
		l.CursorSpace[i].next = i + 1
		l.CursorSpace[i].l = l
	}
	l.CursorSpace[SpaceSize-1].next = 0
}

func (l *CursorList[T]) Next(p Position) Position {
	return l.CursorSpace[p].next
}

func (l *CursorList[T]) Val(p Position) T {
	return l.CursorSpace[p].Val
}

func (l *CursorList[T]) Node(p Position) Node[T] {
	return l.CursorSpace[p]
}
