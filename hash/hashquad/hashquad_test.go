package hashquad

import (
	"fmt"
	"testing"
)

const NumItems = 400

func TestHashQuad(t *testing.T) {
	currentSize := 13
	h, err := New(currentSize)
	if err != nil {
		t.Fatal(err.Error())
	}

	for i, j := 0, 0; i < NumItems; i, j = i+1, j+71 {
		if i > currentSize/2 {
			h = h.Rehash()
			fmt.Println("Rehashing...")
			currentSize *= 2
		}
		h.Insert(j)
	}

	for i, j := 0, 0; i < NumItems; i, j = i+1, j+71 {
		if p := h.Find(j); h.Retrieve(p) != j {
			t.Fatalf("Error at %d\n", j)
		}
	}

	fmt.Println("End of program.")
}
