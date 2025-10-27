package binaryheap

import (
	"fmt"
	"testing"
)

const MaxSize = 1000

func TestBinHeap(t *testing.T) {
	h, err := New(MaxSize)
	if err != nil {
		t.Fatal(err)
	}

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
	fmt.Println("Done...")
}
