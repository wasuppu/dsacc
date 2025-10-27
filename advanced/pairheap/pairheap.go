package pairheap

const MaxSiblings = 1000

var TreeArray [MaxSiblings]*Node

type Node struct {
	Val         int
	LeftChild   *Node
	NextSibling *Node
	Prev        *Node
}

func compareAndLink(first, second *Node) *Node {
	if second == nil {
		return first
	} else if first.Val <= second.Val {
		second.Prev = first
		first.NextSibling = second.NextSibling
		if first.NextSibling != nil {
			first.NextSibling.Prev = first
		}
		second.NextSibling = first.LeftChild
		if second.NextSibling != nil {
			second.NextSibling.Prev = second
		}
		first.LeftChild = second
		return first
	} else {
		second.Prev = first.Prev
		first.Prev = second
		first.NextSibling = second.LeftChild
		if first.NextSibling != nil {
			first.NextSibling.Prev = first
		}
		second.LeftChild = first
		return second
	}
}

func combineSiblings(firstSibling *Node) *Node {
	if firstSibling.NextSibling == nil {
		return firstSibling
	}

	num := 0
	for num = 0; firstSibling != nil; num++ {
		TreeArray[num] = firstSibling
		firstSibling.Prev.NextSibling = nil
		firstSibling = firstSibling.NextSibling
	}
	TreeArray[num] = nil

	i := 0
	for i = 0; i+1 < num; i += 2 {
		TreeArray[i] = compareAndLink(TreeArray[i], TreeArray[i+1])
	}

	j := i - 2
	if j == num-3 {
		TreeArray[j] = compareAndLink(TreeArray[j], TreeArray[j+2])
	}

	for ; j >= 2; j -= 2 {
		TreeArray[j-2] = compareAndLink(TreeArray[j-2], TreeArray[j])
	}

	return TreeArray[0]
}

type PairHeap struct {
	*Node
}

func New() *PairHeap {
	return &PairHeap{}
}

func (h *PairHeap) Insert(x int) *Node {
	n := &Node{x, nil, nil, nil}
	if h.Node == nil {
		h.Node = n
	} else {
		h.Node = compareAndLink(h.Node, n)
	}
	return n
}

func (h *PairHeap) DecreaseKey(n *Node, delta int) *Node {
	if delta < 0 {
		panic("DecreaseKey called with negative Delta")
	}

	n.Val -= delta
	if n == h.Node {
		return h.Node
	}

	if n.NextSibling != nil {
		n.NextSibling.Prev = n.Prev
	}
	if n.Prev.LeftChild == n {
		n.Prev.LeftChild = n.NextSibling
	} else {
		n.Prev.NextSibling = n.NextSibling
	}

	n.NextSibling = nil
	h.Node = compareAndLink(h.Node, n)
	return h.Node
}

func (h *PairHeap) DeleteMin() int {
	if h.IsEmpty() {
		panic("Pairing heap is empty!")
	}
	minitem := h.Val
	if h.LeftChild != nil {
		h.Node = combineSiblings(h.LeftChild)
	} else {
		h.Node = nil
	}
	return minitem
}

func (h *PairHeap) IsEmpty() bool {
	return h.Node == nil
}
