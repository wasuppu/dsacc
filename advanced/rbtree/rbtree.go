package rbtree

const NegInfinity = -10000

type ColorType int

const (
	Red ColorType = iota
	Black
)

var NullNode *Node
var X, P, GP, GGP *Node

type Node struct {
	Val   int
	Left  *Node
	Right *Node
	Color ColorType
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

type RBTree struct {
	*Node
}

func New() *RBTree {
	NullNode = &Node{}
	NullNode.Left = NullNode
	NullNode.Right = NullNode
	NullNode.Color = Black
	NullNode.Val = 12345

	t := &RBTree{}
	t.Node = &Node{Left: NullNode, Right: NullNode, Color: Black, Val: NegInfinity}
	return t
}

func rotate(x int, parent *Node) *Node {
	if x < parent.Val {
		if x < parent.Left.Val {
			parent.Left = singleRotateWithLeft(parent.Left)
		} else {
			parent.Left = singleRotateWithRight(parent.Left)
		}
		return parent.Left
	} else {
		if x < parent.Right.Val {
			parent.Right = singleRotateWithLeft(parent.Right)
		} else {
			parent.Right = singleRotateWithRight(parent.Right)
		}
		return parent.Right
	}
}

func handleReorient(x int, n *Node) {
	X.Color = Red
	X.Left.Color = Black
	X.Right.Color = Black

	if P.Color == Red {
		GP.Color = Red
		if (x < GP.Val) != (x < P.Val) {
			P = rotate(x, GGP)
		}
		X = rotate(x, GGP)
		X.Color = Black
	}
	n.Right.Color = Black
}

func (t *RBTree) Insert(x int) *Node {
	X = t.Node
	P = t.Node
	GP = t.Node
	NullNode.Val = x

	for X.Val != x {
		GGP = GP
		GP = P
		P = X
		if x < X.Val {
			X = X.Left
		} else {
			X = X.Right
		}
		if X.Left.Color == Red && X.Right.Color == Red {
			handleReorient(x, t.Node)
		}
	}

	if X != NullNode {
		return NullNode
	}

	X = &Node{Val: x, Left: NullNode, Right: NullNode}
	if x < P.Val {
		P.Left = X
	} else {
		P.Right = X
	}
	handleReorient(x, t.Node)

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

func (t *RBTree) Find(x int) *Node {
	return find(x, t.Node)
}

func (t *RBTree) FindMin() *Node {
	n := t.Node.Right
	for n.Left != NullNode {
		n = n.Left
	}
	return n
}

func (t *RBTree) FindMax() *Node {
	n := t.Node
	for n.Right != NullNode {
		n = n.Right
	}
	return n
}

func (t *RBTree) Remove() {
	panic("Remove is unimplemented\n")
}
