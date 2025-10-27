package avltree

import (
	"fmt"
	"testing"
)

func TestAVLTree(t *testing.T) {
	tree := New[int]()

	j := 0
	for range 50 {
		tree.Insert(j)
		j = (j + 7) % 50
	}

	for i := range 50 {
		if p := tree.Find(i); p == nil || p.Val != i {
			t.Fatalf("Error at %d\n", i)
		}
	}

	for i := 0; i < 50; i += 2 {
		tree.Delete(i)
	}

	for i := 1; i < 50; i += 2 {
		if p := tree.Find(i); p == nil || p.Val != i {
			t.Fatalf("Error at %d\n", i)
		}
	}

	for i := 0; i < 50; i += 2 {
		if p := tree.Find(i); p != nil {
			t.Fatalf("Error at %d\n", i)
		}
	}

	fmt.Printf("Min is %d, Max is %d\n", tree.FindMin().Val, tree.FindMax().Val)
}
