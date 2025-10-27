package aatree

import (
	"fmt"
	"testing"
)

const NumItems = 20

func TestAATree(t *testing.T) {
	tree := New()

	for i, j := 0, 0; i < NumItems; i, j = i+1, (j+7)%NumItems {
		tree.Insert(j)
	}

	for i := range NumItems {
		if n := tree.Find(i); n == NullNode || n.Val != i {
			fmt.Printf("Error1 at %d, %v\n", i, n)
		}
	}

	for i := 0; i < NumItems; i += 2 {
		tree.Remove(i)
	}

	for i := 1; i < NumItems; i += 2 {
		if n := tree.Find(i); n == NullNode || n.Val != i {
			fmt.Printf("Error2 at %d, %v\n", i, n)
		}
	}

	for i := 0; i < NumItems; i += 2 {
		if n := tree.Find(i); n != NullNode {
			fmt.Printf("Error3 at %d, %v\n", i, n)
		}
	}

	fmt.Printf("Min is %d\n", tree.FindMin().Val)
	fmt.Printf("Max is %d\n", tree.FindMax().Val)
}
