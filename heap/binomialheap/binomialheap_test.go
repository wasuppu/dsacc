package binomialheap

import (
	"fmt"
	"testing"
)

const MaxSize = 12000

func TestBinomialHeap(t *testing.T) {
	h := New()

	for i, j := 0, MaxSize/2; i < MaxSize; i, j = i+1, (j+71)%MaxSize {
		h.Insert(j)
	}

	j := 0
	for !h.IsEmpty() {
		if h.DeleteMin() != j {
			t.Fatalf("Error in DeleteMin, %d\n", j)
		}
		j++
	}
	if j != MaxSize {
		t.Fatal("Error in counting")
	}
	fmt.Println("Done...")
}
