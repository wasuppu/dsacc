package splaytree

import (
	"fmt"
	"testing"
)

const NumItems = 500

func TestSplayTree(t *testing.T) {
	tree := New[int]()

	for i, j := 0, 0; i < NumItems; i, j = i+1, (j+7)%NumItems {
		tree.Insert(j)
	}

	for range 2 {
		for i := range NumItems {
			if n := tree.Find(i); n.Val != i {
				fmt.Printf("Error1 at %d, val %d\n", i, n.Val)
			}
		}
	}

	fmt.Println("Entering remove")

	for i := 0; i < NumItems; i += 2 {
		tree.Remove(i)
	}

	for i := 1; i < NumItems; i += 2 {
		if n := tree.Find(i); n.Val != i {
			fmt.Printf("Error2 at %d, val %d\n", i, n.Val)
		}
	}

	for i := 0; i < NumItems; i += 2 {
		if n := tree.Find(i); n.Val == i {
			fmt.Printf("Error3 at %d, val %d\n", i, n.Val)
		}
	}

	fmt.Printf("Min is %d\n", tree.FindMin().Val)
	fmt.Printf("Max is %d\n", tree.FindMax().Val)
}
