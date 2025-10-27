package disjsets

import (
	"fmt"
	"testing"
)

func TestDijset(t *testing.T) {
	s := New()
	k := 1
	for k <= 8 {
		j := 1
		for j < NumSets {
			set1 := s.Find(j)
			set2 := s.Find(j + k)
			s.SetUnion(set1, set2)
			j += 2 * k
		}
		k *= 2
	}

	for i := 1; i <= NumSets; i++ {
		set1 := s.Find(i)
		fmt.Printf("%d**", set1)
	}
	fmt.Println()
}
