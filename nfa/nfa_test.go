package nfa

import (
	"fmt"
	"testing"
)

func TestNFA(t *testing.T) {
	regexp := "(A*B|AC)D"
	nfa := New(regexp)
	txt := "ACD"
	fmt.Println(nfa.recognizes(txt))
}
