package rbtree

import (
	"fmt"
	"testing"
)

const NumItems = 800

func TestRBTree(t *testing.T) {
	tree := New()

	for i, j := 0, 0; i < NumItems; i, j = i+1, (j+7)%NumItems {
		tree.Insert(j)
	}

	for i := range NumItems {
		if n := tree.Find(i); n == NullNode || n.Val != i {
			fmt.Printf("Error at %d, %v\n", i, n)
		}
	}

	fmt.Printf("Min is %d\n", tree.FindMin().Val)
	fmt.Printf("Max is %d\n", tree.FindMax().Val)
}
