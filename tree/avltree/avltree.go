package avltree

import (
	"cmp"
	"fmt"
	"strings"
)

type Node[T cmp.Ordered] struct {
	Val         T
	Left, Right *Node[T]
	Height      int
}

func (n *Node[T]) FindMin() *Node[T] {
	if n.Left == nil {
		return n
	} else {
		return n.Left.FindMin()
	}
}

func (t *Node[T]) FindMax() *Node[T] {
	if t.Right == nil {
		return (*Node[T])(t)
	} else {
		return t.Right.FindMax()
	}
}

func printSubTree[T cmp.Ordered](n *Node[T], prefix string, isTail bool) string {
	var buf strings.Builder

	if n == nil {
		return ""
	}

	connector := "├── "
	ident := "│   "
	if isTail {
		connector = "└── "
		ident = "    "
	}

	buf.WriteString(fmt.Sprintf("\n%s%s%v", prefix, connector, n.Val))
	newPrefix := prefix + ident
	buf.WriteString(printSubTree(n.Left, newPrefix, n.Right == nil))
	buf.WriteString(printSubTree(n.Right, newPrefix, true))
	return buf.String()
}

func (n *Node[T]) String() string {
	if n == nil {
		return "nil"
	}
	var buf strings.Builder
	buf.WriteString(fmt.Sprint(n.Val))
	buf.WriteString(printSubTree(n.Left, "", n.Right == nil))
	buf.WriteString(printSubTree(n.Right, "", true))
	return buf.String()
}

type AVLTree[T cmp.Ordered] struct {
	*Node[T]
}

func New[T cmp.Ordered](values ...T) *AVLTree[T] {
	l := &AVLTree[T]{}

	for _, v := range values {
		l.Insert(v)
	}

	return l
}

func find[T cmp.Ordered](x T, n *Node[T]) *Node[T] {
	if n == nil {
		return nil
	}
	if x < n.Val {
		return find(x, n.Left)
	} else if x > n.Val {
		return find(x, n.Right)
	} else {
		return n
	}
}

func (t *AVLTree[T]) Find(x T) *Node[T] {
	return find(x, t.Node)
}

func singleRotateWithLeft[T cmp.Ordered](k2 *Node[T]) *Node[T] {
	k1 := k2.Left
	k2.Left = k1.Right
	k1.Right = k2

	k2.Height = max(height(k2.Left), height(k2.Right)) + 1
	k1.Height = max(height(k1.Left), height(k2)) + 1

	return k1
}

func singleRotateWithRight[T cmp.Ordered](k1 *Node[T]) *Node[T] {
	k2 := k1.Right
	k1.Right = k2.Left
	k2.Left = k1

	k1.Height = max(height(k1.Left), height(k1.Right)) + 1
	k2.Height = max(height(k2.Right), height(k1)) + 1

	return k2
}

func doubleRotateWithLeft[T cmp.Ordered](k3 *Node[T]) *Node[T] {
	k3.Left = singleRotateWithRight(k3.Left)

	return singleRotateWithLeft(k3)
}

func doubleRotateWithRight[T cmp.Ordered](k1 *Node[T]) *Node[T] {
	k1.Right = singleRotateWithLeft(k1.Right)

	return singleRotateWithRight(k1)
}

func height[T cmp.Ordered](n *Node[T]) int {
	if n == nil {
		return -1
	} else {
		return n.Height
	}
}

func insert[T cmp.Ordered](x T, n *Node[T]) *Node[T] {
	if n == nil {
		n = &Node[T]{x, nil, nil, 0}
	} else if x < n.Val {
		n.Left = insert(x, n.Left)
		if height(n.Left)-height(n.Right) == 2 {
			if x < n.Left.Val {
				n = singleRotateWithLeft(n)
			} else {
				n = doubleRotateWithLeft(n)
			}
		}
	} else if x > n.Val {
		n.Right = insert(x, n.Right)
		if height(n.Right)-height(n.Left) == 2 {
			if x > n.Right.Val {
				n = singleRotateWithRight(n)
			} else {
				n = doubleRotateWithRight(n)
			}
		}
	}

	n.Height = max(height(n.Left), height(n.Right)) + 1
	return n
}

func (t *AVLTree[T]) Insert(x T) *Node[T] {
	t.Node = insert(x, t.Node)
	return t.Node
}

func delete[T cmp.Ordered](x T, n *Node[T]) *Node[T] {
	if n == nil {
		return nil
	} else if x < n.Val {
		n.Left = delete(x, n.Left)
	} else if x > n.Val {
		n.Right = delete(x, n.Right)
	} else {
		if n.Left != nil && n.Right != nil {
			tmp := n.Right.FindMin()
			n.Val = tmp.Val
			n.Right = delete(n.Val, n.Right)
		} else {
			if n.Left == nil {
				n = n.Right
			} else if n.Right == nil {
				n = n.Left
			}
		}
	}
	return n
}

func (t *AVLTree[T]) Delete(x T) *Node[T] {
	t.Node = delete(x, t.Node)
	return t.Node
}
