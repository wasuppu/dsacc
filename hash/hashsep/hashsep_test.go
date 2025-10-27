package hashsep

import (
	"fmt"
	"testing"
)

const NumItems = 400

func TestHashSep(t *testing.T) {
	h, err := New(13)
	if err != nil {
		t.Fatal(err.Error())
	}

	for i, j := 0, 0; i < NumItems; i, j = i+1, j+71 {
		h.Insert(j)
	}

	for i, j := 0, 0; i < NumItems; i, j = i+1, j+71 {
		if p := h.Find(j); p == nil || p.Val != j {
			t.Fatalf("Error at %d\n", j)
		}
	}

	fmt.Println("End of program.")
}
