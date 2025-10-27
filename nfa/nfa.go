package nfa

import (
	"dsaac/bag"
	"dsaac/graph/digraph"
	"dsaac/stack/stackli"
)

type nfa struct {
	graph  *digraph.Digraph
	regexp string
	m      int
}

func New(regexp string) *nfa {
	m := len(regexp)
	nfa := nfa{regexp: regexp, m: m, graph: digraph.New(m+1, 0)}
	ops := stackli.New[int]()
	for i := range m {
		lp := i
		switch regexp[i] {
		case '(', '|':
			ops.Push(i)
		case ')':
			or, _ := ops.Pop()

			switch regexp[or] {
			case '|':
				lp, _ = ops.Pop()
				nfa.graph.AddEdge(lp, or+1)
				nfa.graph.AddEdge(or, i)
			case '(':
				lp = or
			}

			if i < m-1 && regexp[i+1] == '*' {
				nfa.graph.AddEdge(lp, i+1)
				nfa.graph.AddEdge(i+1, lp)
			}
			if regexp[i] == '(' || regexp[i] == '*' || regexp[i] == ')' {
				nfa.graph.AddEdge(i, i+1)
			}
		}
	}

	if ops.Size != 0 {
		panic("Invalid regular expression")
	}

	return &nfa
}

func (nfa nfa) recognizes(txt string) bool {
	dfs := digraph.DFS(nfa.graph, 0)
	pc := bag.New[int]()
	for v := 0; v < nfa.graph.V; v++ {
		if dfs.Marked[v] {
			pc.Add(v)
		}
	}

	for i := range txt {
		match := bag.New[int]()
		for v := pc.Iterator(); v.HasNext(); v.Next() {
			if v.Val() == nfa.m {
				continue
			}
			if nfa.regexp[v.Val()] == txt[i] || nfa.regexp[v.Val()] == '.' {
				match.Add(v.Val() + 1)
			}
		}
		if match.IsEmpty() {
			continue
		}

		sources := []int{}
		for it := match.Iterator(); it.HasNext(); it.Next() {
			sources = append(sources, it.Val())
		}
		dfs = digraph.DFS(nfa.graph, sources...)
		pc = bag.New[int]()
		for v := range nfa.graph.V {
			if dfs.Marked[v] {
				pc.Add(v)
			}
		}

		if pc.Size() == 0 {
			return false
		}
	}

	for v := pc.Iterator(); v.HasNext(); v.Next() {
		if v.Val() == nfa.m {
			return true
		}
	}
	return false
}
