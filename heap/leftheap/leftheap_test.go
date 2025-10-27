package leftheap

import (
	"fmt"
	"testing"
)

const MaxSize = 5000

func TestLeftHeap(t *testing.T) {
	h := New[int]()

	for i, j := 0, MaxSize/2; i < MaxSize; i, j = i+1, (j+71)%MaxSize {
		h.Insert(j)
	}

	j := 0
	for !h.IsEmpty() {
		if h.FindMin() != j {
			t.Fatalf("Error in DeleteMin, %d\n", j)
		} else {
			h.DeleteMin()
		}
		j++
	}
	fmt.Println("Done...")
}
