package kdtree

import (
	"fmt"
)

type Node struct {
	Data  [2]int
	Left  *Node
	Right *Node
}

func recursiveInsert(item [2]int, n *Node, level int) *Node {
	if n == nil {
		n = &Node{Data: item}
	} else if item[level] < n.Data[level] {
		if level == 1 {
			level = 0
		} else {
			level = 1
		}
		n.Left = recursiveInsert(item, n.Left, level)
	} else {
		if level == 1 {
			level = 0
		} else {
			level = 1
		}
		n.Right = recursiveInsert(item, n.Right, level)
	}
	return n
}

func recPrintRange(low, high [2]int, n *Node, level int) *Node {
	if n != nil {
		if low[0] <= n.Data[0] &&
			n.Data[0] <= high[0] &&
			low[1] <= n.Data[1] &&
			n.Data[1] <= high[1] {
			fmt.Printf("(%d,%d)\n",
				n.Data[0], n.Data[1])
		}

		if low[level] <= n.Data[level] {
			if level == 1 {
				level = 0
			} else {
				level = 1
			}
			recPrintRange(low, high, n.Left, level)
		}

		if high[level] >= n.Data[level] {
			if level == 1 {
				level = 0
			} else {
				level = 1
			}
			recPrintRange(low, high, n.Right, level)
		}
	}
	return n
}

type KdTree struct {
	*Node
}

func New() *KdTree {
	t := &KdTree{}
	return t
}

func (t *KdTree) Insert(item [2]int) {
	if t.Node == nil {
		t.Node = &Node{Data: item}
	} else {
		t.Node = recursiveInsert(item, t.Node, 0)
	}
}

func (t *KdTree) PrintRange(low, high [2]int) {
	recPrintRange(low, high, t.Node, 0)
}
