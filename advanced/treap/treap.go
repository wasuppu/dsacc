package treap

import "math/rand"

const Infinity = 32767

var NullNode *Node

type Node struct {
	Val      int
	Left     *Node
	Right    *Node
	Priority int
}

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

func insert(x int, n *Node) *Node {
	if n == NullNode {
		n = &Node{Val: x, Priority: Random(), Left: NullNode, Right: NullNode}
		return n
	} else if x < n.Val {
		n.Left = insert(x, n.Left)
		if n.Left.Priority < n.Priority {
			n = singleRotateWithLeft(n)
		}
	} else if x > n.Val {
		n.Right = insert(x, n.Right)
		if n.Right.Priority < n.Priority {
			n = singleRotateWithRight(n)
		}
	}
	return n
}

type Treap struct {
	*Node
}

func New() *Treap {
	NullNode = &Node{}
	NullNode.Left = NullNode
	NullNode.Right = NullNode
	NullNode.Priority = Infinity
	return &Treap{Node: NullNode}
}

func (t *Treap) Insert(x int) *Node {
	t.Node = insert(x, t.Node)
	return t.Node
}

func find(x int, n *Node) *Node {
	if n == NullNode {
		return NullNode
	}
	if x < n.Val {
		return find(x, n.Left)
	} else if x > n.Val {
		return find(x, n.Right)
	} else {
		return n
	}
}

func (t *Treap) Find(x int) *Node {
	return find(x, t.Node)
}

func remove(x int, n *Node) *Node {
	if n == NullNode {
		return NullNode
	}

	if x < n.Val {
		n.Left = remove(x, n.Left)
	} else if x > n.Val {
		n.Right = remove(x, n.Right)
	} else {
		if n.Left == NullNode {
			return n.Right
		} else if n.Right == NullNode {
			return n.Left
		}

		if n.Left.Priority < n.Right.Priority {
			n = singleRotateWithLeft(n)
			n.Right = remove(x, n.Right)
		} else {
			n = singleRotateWithRight(n)
			n.Left = remove(x, n.Left)
		}
	}

	return n
}

func (t *Treap) Remove(x int) {
	t.Node = remove(x, t.Node)
}

func findMin(n *Node) *Node {
	if n == NullNode {
		return NullNode
	} else if n.Left == NullNode {
		return n
	} else {
		return findMin(n.Left)
	}
}

func (t *Treap) FindMin() *Node {
	return findMin(t.Node)
}

func (t *Treap) FindMax() *Node {
	n := t.Node
	if n != NullNode {
		for n.Right != NullNode {
			n = n.Right
		}
	}
	return n
}

func Random() int {
	return rand.Int() - 1
}
