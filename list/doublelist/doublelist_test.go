package doublelist

import (
	"fmt"
	"testing"
)

func TestDoubleList(t *testing.T) {
	l := New[int]()
	l.MakeEmpty()
	p := l.Header()
	fmt.Println(l)

	for i := range 10 {
		l.Insert(i, p)
		fmt.Println(l)
		p = p.Next()
	}

	for i := 0; i < 10; i += 2 {
		l.Delete(i)
	}

	for i := range 10 {
		if (i%2 == 0) == (l.Find(i) != nil) {
			t.Fatalf("find %d fails in %s", i, l)
		}
	}

	fmt.Println(l)
	l.DeleteList()
	fmt.Println(l)
}
