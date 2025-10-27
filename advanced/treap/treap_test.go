package treap

import (
	"fmt"
	"testing"
)

const NumItems = 12000

func TestTreap(t *testing.T) {
	th := New()

	for i, j := 0, 0; i < NumItems; i, j = i+1, (j+7)%NumItems {
		th.Insert(j)
	}

	for i := range NumItems {
		if n := th.Find(i); n == NullNode || n.Val != i {
			fmt.Printf("Error1 at %d, %v\n", i, n)
		}
	}

	for i := 0; i < NumItems; i += 2 {
		th.Remove(i)
	}

	for i := 1; i < NumItems; i += 2 {
		if n := th.Find(i); n == NullNode || n.Val != i {
			fmt.Printf("Error2 at %d, %v\n", i, n)
		}
	}

	for i := 0; i < NumItems; i += 2 {
		if n := th.Find(i); n != NullNode {
			fmt.Printf("Error3 at %d, %v\n", i, n)
		}
	}

	fmt.Printf("Min is %d\n", th.FindMin().Val)
	fmt.Printf("Max is %d\n", th.FindMax().Val)
}
