package stackli

import (
	"fmt"
	"testing"
)

func TestStackli(t *testing.T) {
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
