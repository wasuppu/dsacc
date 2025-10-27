package stackar

import (
	"fmt"
	"testing"
)

func TestStackar(t *testing.T) {
	s := New[int]()
	for i := range 10 {
		s.Push(i)
	}

	for !s.IsEmpty() {
		if v, ok := s.Top(); ok {
			fmt.Printf("%v\n", v)
		}
		s.Pop()
	}

	s.MakeEmpty()
}
