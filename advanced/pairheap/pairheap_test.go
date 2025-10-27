package pairheap

import (
	"fmt"
	"testing"
)

const MaxSize = 500

func TestPairHeap(t *testing.T) {
	h := New()
	var p [MaxSize]*Node
	for i, j := 0, MaxSize/2; i < MaxSize; i, j = i+1, (j+71)%MaxSize {
		p[j] = h.Insert(j + MaxSize)
	}

	fmt.Println("Done inserting")

	for i, j := 0, MaxSize/2; i < MaxSize; i, j = i+1, (j+51)%MaxSize {
		h.DecreaseKey(p[j], MaxSize)
	}

	j := 0
	for !h.IsEmpty() {
		if item := h.DeleteMin(); item != j {
			fmt.Printf("Error in DeleteMin %d, %d\n", item, j)
		}
		j++
	}

	fmt.Println("Done")
}
