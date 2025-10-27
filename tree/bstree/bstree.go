package bstree

import (
	"cmp"
	"fmt"
	"strings"
)

type Node[T cmp.Ordered] struct {
	Val         T
	Left, Right *Node[T]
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

type BSTree[T cmp.Ordered] struct {
	*Node[T]
}

func New[T cmp.Ordered](values ...T) *BSTree[T] {
	l := &BSTree[T]{}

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

func (t *BSTree[T]) Find(x T) *Node[T] {
	return find(x, t.Node)
}

func insert[T cmp.Ordered](x T, n *Node[T]) *Node[T] {
	if n == nil {
		n = &Node[T]{x, nil, nil}
	} else if x < n.Val {
		n.Left = insert(x, n.Left)
	} else if x > n.Val {
		n.Right = insert(x, n.Right)
	}
	return n
}

func (t *BSTree[T]) Insert(x T) *Node[T] {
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

func (t *BSTree[T]) Delete(x T) *Node[T] {
	t.Node = delete(x, t.Node)
	return t.Node
}
