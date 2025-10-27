package leftheap

import "cmp"

type Node[T cmp.Ordered] struct {
	Val         T
	Left, Right *Node[T]
	Npl         int
}

func (n *Node[T]) SwapChildren() {
	t := n.Left
	n.Left = n.Right
	n.Right = t
}

func merge[T cmp.Ordered](h1, h2 *Node[T]) *Node[T] {
	if h1.Left == nil {
		h1.Left = h2
	} else {
		h1.Right = Merge(h1.Right, h2)
		if h1.Left.Npl < h1.Right.Npl {
			h1.SwapChildren()
		}
		h1.Npl = h1.Right.Npl + 1
	}
	return h1
}

func Merge[T cmp.Ordered](h1, h2 *Node[T]) *Node[T] {
	if h1 == nil {
		return h2
	}
	if h2 == nil {
		return h1
	}
	if h1.Val < h2.Val {
		return merge(h1, h2)
	} else {
		return merge(h2, h1)
	}
}

type PriorityQueue[T cmp.Ordered] struct {
	*Node[T]
}

func New[T cmp.Ordered]() *PriorityQueue[T] {
	return &PriorityQueue[T]{}
}

func (h *PriorityQueue[T]) Insert(x T) *Node[T] {
	singleNode := &Node[T]{x, nil, nil, 0}
	h.Node = Merge(singleNode, h.Node)
	return h.Node
}

func (h *PriorityQueue[T]) DeleteMin() *Node[T] {
	leftHeap := h.Node.Left
	rightHeap := h.Node.Right
	h.Node = Merge(leftHeap, rightHeap)
	return h.Node
}

func (h *PriorityQueue[T]) FindMin() T {
	if !h.IsEmpty() {
		return h.Val
	}
	var t T
	return t
}

func (h *PriorityQueue[T]) IsEmpty() bool {
	return h.Node == nil
}
