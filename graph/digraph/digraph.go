package digraph

import (
	"dsaac/bag"
	"fmt"
	"strings"
)

type Digraph struct {
	V, E     int
	adj      []*bag.Bag[int]
	indegree []int
}

func New(v, e int, edges ...[2]int) *Digraph {
	g := Digraph{V: v, E: e}
	for range v {
		g.adj = append(g.adj, &bag.Bag[int]{})
	}
	g.indegree = make([]int, g.V)
	for _, edge := range edges {
		g.AddEdge(edge[0], edge[1])
	}
	return &g
}

func (g *Digraph) AddEdge(v, w int) {
	g.adj[v].Add(w)
	g.indegree[w]++
	g.E++
}

func (g *Digraph) OutDegree(v int) int {
	return g.adj[v].Size()
}

func (g *Digraph) InDegree(v int) int {
	return g.indegree[v]
}

func (g *Digraph) String() string {
	var s strings.Builder
	s.WriteString(fmt.Sprintf("%d vertices, %d edges\n", g.V, g.E))
	for v := range g.V {
		s.WriteString(fmt.Sprintf("%d: ", v))
		for w := g.adj[v].Iterator(); w.HasNext(); w.Next() {
			s.WriteString(fmt.Sprintf("%d ", w.Val()))
		}
		s.WriteString(fmt.Sprintln())
	}
	return s.String()
}

type dfs struct {
	Marked []bool
}

func DFS(g *Digraph, sources ...int) *dfs {
	dfs := dfs{}
	dfs.Marked = make([]bool, g.V)
	for _, s := range sources {
		dfs.search(g, s)
	}
	return &dfs
}

func (d *dfs) search(g *Digraph, v int) {
	d.Marked[v] = true

	for w := g.adj[v].Iterator(); w.HasNext(); w.Next() {
		if !d.Marked[w.Val()] {
			d.search(g, w.Val())
		}
	}
}
