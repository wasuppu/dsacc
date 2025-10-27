package kdtree

import (
	"fmt"
	"testing"
)

func TestKdTree(t *testing.T) {
	tree := New()

	fmt.Println("Starting program")
	for i := 300; i < 370; i++ {
		item := [2]int{i, 2500 - i}
		tree.Insert(item)
	}

	fmt.Println("Insertions complete")
	l := [2]int{70, 2186}
	h := [2]int{1200, 2200}
	tree.PrintRange(l, h)
	fmt.Println("Done")
}
