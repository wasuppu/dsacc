package splaytree

import (
	"cmp"
)

const (
	Infinity    = 30000
	NegInfinity = -Infinity
)

type Node struct {
	Val         int
	Left, Right *Node
}

var NullNode *Node
var header Node

func singleRotateWithLeft(k2 *Node) *Node {
	k1 := k2.Left
	k2.Left = k1.Right
	k1.Right = k2
	return k1
}

func singleRotateWithRight(k1 *Node) *Node {
	k2 := k1.Right
	k1.Right = k2.Left
	k2.Left = k1
	return k2
}

func Splay(x int, n *Node) *Node {
	if n == NullNode || n == nil {
		return n
	}

	header.Left = NullNode
	header.Right = NullNode
	leftTreeMax := &header
	rightTreeMin := &header
	NullNode.Val = x

	for x != n.Val {
		if x < n.Val {
			if n.Left == nil {
				break
			}

			if x < n.Left.Val {
				n = singleRotateWithLeft(n)
			}

			if n.Left == NullNode {
				break
			}

			rightTreeMin.Left = n
			rightTreeMin = n
			n = n.Left
		} else {
			if n.Right == nil {
				break
			}

			if x > n.Right.Val {
				n = singleRotateWithRight(n)
			}

			if n.Right == NullNode {
				break
			}

			leftTreeMax.Right = n
			leftTreeMax = n
			n = n.Right
		}
	}

	leftTreeMax.Right = n.Left
	rightTreeMin.Left = n.Right
	n.Left = header.Right
	n.Right = header.Left

	return n
}

type SplayTree struct {
	*Node
}

func New[T cmp.Ordered]() *SplayTree {
	NullNode = &Node{}
	NullNode.Left = NullNode
	NullNode.Right = NullNode
	return &SplayTree{Node: NullNode}
}

func (t *SplayTree) Insert(x int) *Node {
	n := &Node{x, NullNode, NullNode}
	if t.Node == NullNode {
		t.Node = n
		return t.Node
	}

	t.Node = Splay(x, t.Node)
	if x < t.Node.Val {
		n.Left = t.Node.Left
		n.Right = t.Node
		t.Node.Left = NullNode
		t.Node = n
	} else if t.Node.Val < x {
		n.Right = t.Node.Right
		n.Left = t.Node
		t.Node.Right = NullNode
		t.Node = n
	}

	return t.Node
}

func (t *SplayTree) Find(x int) *Node {
	t.Node = Splay(x, t.Node)
	return t.Node
}

func (t *SplayTree) FindMin() *Node {
	return Splay(NegInfinity, t.Node)
}

func (t *SplayTree) FindMax() *Node {
	return Splay(Infinity, t.Node)
}

func (t *SplayTree) Remove(x int) *Node {
	if t.Node == NullNode {
		return t.Node
	}

	t.Node = Splay(x, t.Node)
	if x == t.Val {
		var nt *Node
		if t.Node.Left == NullNode {
			nt = t.Node.Right
		} else {
			nt = t.Node.Left
			nt = Splay(x, nt)
			nt.Right = t.Node.Right
		}
		t.Node = nt
	}

	return t.Node
}
