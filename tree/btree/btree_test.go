package btree

import (
	"cmp"
	"fmt"
	"testing"
)

const M = 4

type BTree[T cmp.Ordered] struct {
	root   *Node[T]
	height int
	n      int
}

type Node[T cmp.Ordered] struct {
	m        int
	children []*Entry[T]
}

type Entry[T cmp.Ordered] struct {
	key  T
	val  any
	next *Node[T]
}

func New[T cmp.Ordered]() *BTree[T] {
	return &BTree[T]{
		root:   NewNode[T](0),
		height: 0,
		n:      0,
	}
}

func NewNode[T cmp.Ordered](k int) *Node[T] {
	return &Node[T]{
		m:        k,
		children: make([]*Entry[T], M),
	}
}

func (bt *BTree[T]) IsEmpty() bool {
	return bt.Size() == 0
}

func (bt *BTree[T]) Size() int {
	return bt.n
}

func (bt *BTree[T]) Height() int {
	return bt.height
}

func (bt *BTree[T]) Get(key T) any {
	return bt.search(bt.root, key, bt.height)
}

func (bt *BTree[T]) search(x *Node[T], key T, ht int) any {
	if ht == 0 {
		for j := 0; j < x.m; j++ {
			if key == x.children[j].key {
				return x.children[j].val
			}
		}
	} else {
		for j := 0; j < x.m; j++ {
			if j+1 == x.m || key < x.children[j+1].key {
				return bt.search(x.children[j].next, key, ht-1)
			}
		}
	}
	return nil
}

func (bt *BTree[T]) Put(key T, val any) {
	u := bt.insert(bt.root, key, val, bt.height)
	bt.n++
	if u == nil {
		return
	}
	t := NewNode[T](2)
	t.children[0] = &Entry[T]{key: bt.root.children[0].key, next: bt.root}
	t.children[1] = &Entry[T]{key: u.children[0].key, next: u}
	bt.root = t
	bt.height++
}

func (bt *BTree[T]) insert(h *Node[T], key T, val any, ht int) *Node[T] {
	j := 0
	t := &Entry[T]{key: key, val: val}

	if ht == 0 {
		for j = 0; j < h.m; j++ {
			if key < h.children[j].key {
				break
			}
		}
	} else {
		for j = 0; j < h.m; j++ {
			if j+1 == h.m || key < h.children[j+1].key {
				u := bt.insert(h.children[j].next, key, val, ht-1)
				if u == nil {
					return nil
				}
				t.key = u.children[0].key
				t.val = nil
				t.next = u
				j++
				break
			}
		}
	}

	for i := h.m; i > j; i-- {
		h.children[i] = h.children[i-1]
	}
	h.children[j] = t
	h.m++
	if h.m < M {
		return nil
	}
	return bt.split(h)
}

func (bt *BTree[T]) split(h *Node[T]) *Node[T] {
	t := NewNode[T](M / 2)
	h.m = M / 2
	for j := range M / 2 {
		t.children[j] = h.children[M/2+j]
	}
	return t
}

func (bt *BTree[T]) String() string {
	return bt.toString(bt.root, bt.height, "") + "\n"
}

func (bt *BTree[T]) toString(h *Node[T], ht int, indent string) string {
	s := ""
	if ht == 0 {
		for j := 0; j < h.m; j++ {
			s += fmt.Sprintf("%s%v %v\n", indent, h.children[j].key, h.children[j].val)
		}
	} else {
		for j := 0; j < h.m; j++ {
			if j > 0 {
				s += fmt.Sprintf("%s(%v)\n", indent, h.children[j].key)
			}
			s += bt.toString(h.children[j].next, ht-1, indent+"     ")
		}
	}
	return s
}

func TestBtree(t *testing.T) {
	st := New[string]()

	st.Put("www.cs.princeton.edu", "128.112.136.12")
	st.Put("www.princeton.edu", "128.112.128.15")
	st.Put("www.yale.edu", "130.132.143.21")

	fmt.Println("cs.princeton.edu:", st.Get("www.cs.princeton.edu"))
	fmt.Println("princeton.edu:", st.Get("www.princeton.edu"))
	fmt.Println("yale.edu:", st.Get("www.yale.edu"))
	fmt.Println("Size:", st.Size())
	fmt.Println("Height:", st.Height())
	fmt.Println(st)
}
