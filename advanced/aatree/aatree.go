package aatree

var NullNode *Node
var Delete, Last *Node

type Node struct {
	Val   int
	Left  *Node
	Right *Node
	Level int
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

type AATree struct {
	*Node
}

func New() *AATree {
	NullNode = &Node{}
	NullNode.Left = NullNode
	NullNode.Right = NullNode
	NullNode.Level = 0
	return &AATree{Node: NullNode}
}

func insert(x int, n *Node) *Node {
	if n == NullNode {
		n = &Node{Val: x, Level: 1, Left: NullNode, Right: NullNode}
		return n
	} else if x < n.Val {
		n.Left = insert(x, n.Left)
	} else if x > n.Val {
		n.Right = insert(x, n.Right)
	}

	return n
}

func skew(n *Node) *Node {
	if n.Left.Level == n.Level {
		n = singleRotateWithLeft(n)
	}
	return n
}

func split(n *Node) *Node {
	if n.Right.Right.Level == n.Level {
		n = singleRotateWithRight(n)
		n.Level++
	}
	return n
}

func (t *AATree) Insert(x int) *Node {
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

func (t *AATree) Find(x int) *Node {
	return find(x, t.Node)
}

func remove(x int, n *Node) *Node {
	if n == NullNode {
		return n
	}

	Last = n
	if x < n.Val {
		n.Left = remove(x, n.Left)
	} else {
		Delete = n
		n.Right = remove(x, n.Right)
	}

	if n == Last {
		if Delete != NullNode && x == Delete.Val {
			Delete.Val = n.Val
			Delete = NullNode
			n = n.Right
			Last = nil
		}
	} else {
		if n.Left.Level < n.Level-1 || n.Right.Level < n.Level-1 {
			n.Level--
			if n.Right.Level > n.Level {
				n.Right.Level = n.Level
			}
			n = skew(n)
			n.Right = skew(n.Right)
			n.Right.Right = skew(n.Right.Right)
			n = split(n)
			n.Right = split(n.Right)
		}
	}

	return n
}

func (t *AATree) Remove(x int) {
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

func (t *AATree) FindMin() *Node {
	return findMin(t.Node)
}

func (t *AATree) FindMax() *Node {
	n := t.Node
	if n != NullNode {
		for n.Right != NullNode {
			n = n.Right
		}
	}
	return n
}
