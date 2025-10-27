package skiplist

const Infinity = 32767

var NullNode *Node
var Bottom, Tail *Node

type Node struct {
	Val   int
	Right *Node
	Down  *Node
}

type SkipList struct {
	*Node
}

func New() *SkipList {
	l := &SkipList{}
	if Bottom == nil {
		Bottom = &Node{}
		Bottom.Right = Bottom
		Bottom.Down = Bottom

		Tail = &Node{Val: Infinity}
		Tail.Right = Tail
	}

	l.Node = &Node{Val: Infinity, Right: Tail, Down: Bottom}
	return l
}

func (l *SkipList) Insert(x int) *Node {
	current := l.Node

	Bottom.Val = x
	for current != Bottom {
		for x > current.Val {
			current = current.Right
		}

		if current.Val > current.Down.Right.Right.Val {
			n := &Node{Right: current.Right, Down: current.Down.Right.Right}
			current.Right = n
			n.Val = current.Val
			current.Val = current.Down.Right.Val
		} else {
			current = current.Down
		}

		if l.Node.Right != Tail {
			n := &Node{Down: l.Node, Right: Tail, Val: Infinity}
			l.Node = n
		}
	}
	return l.Node
}

func (l *SkipList) Find(x int) *Node {
	current := l.Node

	Bottom.Val = x
	for x != current.Val {
		if x < current.Val {
			current = current.Down
		} else {
			current = current.Right
		}
	}

	return current
}
