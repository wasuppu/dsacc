package binomialheap

import (
	"cmp"
)

const (
	MaxTrees = 14
	Capacity = 16383
	Infinity = 30000
)

type Node[T cmp.Ordered] struct {
	Val         T
	LeftChild   *Node[T]
	NextSibling *Node[T]
}

type BinTree *Node[int]

func destoryTree(t BinTree) {
	if t != nil {
		destoryTree(t.LeftChild)
		destoryTree(t.NextSibling)
		t = nil
	}
}

type BinQueue struct {
	CurrentSize int
	trees       [MaxTrees]BinTree
}

func New() *BinQueue {
	return &BinQueue{}
}

func (h *BinQueue) IsEmpty() bool {
	return h.CurrentSize == 0
}

func (h *BinQueue) IsFull() bool {
	return h.CurrentSize == Capacity
}

func (h *BinQueue) MakeEmpty() {
	for i := range h.trees {
		destoryTree(h.trees[i])
	}
	h.CurrentSize = 0
}

func (h *BinQueue) Insert(x int) *BinQueue {
	node := &Node[int]{x, nil, nil}

	item := New()
	item.CurrentSize = 1
	item.trees[0] = node

	return h.Merge(item)
}

func (h *BinQueue) DeleteMin() int {
	if h.IsEmpty() {
		return -Infinity
	}

	minTree := 0
	minItem := Infinity
	for i := range MaxTrees {
		if h.trees[i] != nil && h.trees[i].Val < minItem {
			minItem = h.trees[i].Val
			minTree = i
		}
	}

	deletedTree := h.trees[minTree]
	deletedTree = deletedTree.LeftChild

	deletedQueue := New()
	deletedQueue.CurrentSize = (1 << minTree) - 1
	for j := minTree - 1; j >= 0; j-- {
		deletedQueue.trees[j] = deletedTree
		if deletedTree != nil {
			deletedTree = deletedTree.NextSibling
			deletedQueue.trees[j].NextSibling = nil
		}
	}

	h.trees[minTree] = nil
	h.CurrentSize -= deletedQueue.CurrentSize + 1
	h.Merge(deletedQueue)
	return minItem
}

func (h *BinQueue) FindMin() int {
	if h.IsEmpty() {
		return 0
	}

	minItem := Infinity
	for i := range MaxTrees {
		if h.trees[i] != nil && h.trees[i].Val < minItem {
			minItem = h.trees[i].Val
		}
	}
	return minItem
}

func combineTrees(t1, t2 BinTree) BinTree {
	if t1.Val > t2.Val {
		return combineTrees(t2, t1)
	}
	t2.NextSibling = t1.LeftChild
	t1.LeftChild = t2
	return t1
}

func (h *BinQueue) Merge(h2 *BinQueue) *BinQueue {
	if h.CurrentSize+h2.CurrentSize > Capacity {
		panic("merge would exceed capacity")
	}

	h.CurrentSize += h2.CurrentSize
	var t1, t2, carry BinTree
	for i, j := 0, 1; j <= h.CurrentSize; i, j = i+1, j*2 {
		t1 = h.trees[i]
		t2 = h2.trees[i]

		v := 0
		if t1 != nil {
			v += 1
		}
		if t2 != nil {
			v += 2
		}
		if carry != nil {
			v += 4
		}
		switch v {
		case 0, 1:
		case 2:
			h.trees[i] = t2
			h2.trees[i] = nil
		case 4:
			h.trees[i] = carry
			carry = nil
		case 3:
			carry = combineTrees(t1, t2)
			h.trees[i] = nil
			h2.trees[i] = nil
		case 5:
			carry = combineTrees(t1, carry)
			h.trees[i] = nil
		case 6:
			carry = combineTrees(t2, carry)
			h2.trees[i] = nil
		case 7:
			h.trees[i] = carry
			carry = combineTrees(t1, t2)
			h2.trees[i] = nil
		}
	}
	return h
}
