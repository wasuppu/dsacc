package graph

import (
	"dsaac/bag"
	"dsaac/queue/queueli"
	"fmt"
	"strings"
)

type Graph struct {
	V, E int
	adj  []*bag.Bag[int]
}

func New(v, e int, edges [][2]int) *Graph {
	g := Graph{V: v, E: e}
	for range v {
		g.adj = append(g.adj, &bag.Bag[int]{})
	}
	for _, edge := range edges {
		g.addEdge(edge[0], edge[1])
	}
	return &g
}

func (g *Graph) addEdge(v, w int) {
	g.adj[v].Add(w)
	g.adj[w].Add(v)
	g.E++
}

func (g *Graph) Degree(v int) int {
	return g.adj[v].Size()
}

func (g *Graph) String() string {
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
	EdgeTo []int
	Count  int
	s      int
}

func DFS(g *Graph, s int) *dfs {
	dfs := dfs{s: s}
	dfs.Marked = make([]bool, g.V)
	dfs.EdgeTo = make([]int, g.V)
	dfs.search(g, s)
	return &dfs
}

func (d *dfs) search(g *Graph, v int) {
	d.Marked[v] = true
	d.Count++

	for w := g.adj[v].Iterator(); w.HasNext(); w.Next() {
		if !d.Marked[w.Val()] {
			d.EdgeTo[w.Val()] = v
			d.search(g, w.Val())
		}
	}
}

func (d *dfs) HasPathTo(v int) bool {
	return d.Marked[v]
}

func (d *dfs) PathTo(v int) []int {
	path := []int{}
	if !d.HasPathTo(v) {
		return path
	}
	for x := v; x != d.s; x = d.EdgeTo[x] {
		path = append(path, x)
	}
	path = append(path, d.s)
	return path
}

type bfs struct {
	Marked []bool
	EdgeTo []int
	Count  int
	s      int
}

func BFS(g *Graph, s int) *bfs {
	bfs := bfs{s: s}
	bfs.Marked = make([]bool, g.V)
	bfs.EdgeTo = make([]int, g.V)
	bfs.search(g, s)
	return &bfs
}

func (b *bfs) search(g *Graph, v int) {
	q := queueli.New(v)
	b.Marked[v] = true
	b.Count++
	for !q.IsEmpty() {
		v, _ := q.Dequeue()
		for w := g.adj[v].Iterator(); w.HasNext(); w.Next() {
			if !b.Marked[w.Val()] {
				b.Count++
				b.EdgeTo[w.Val()] = v
				b.Marked[w.Val()] = true
				q.Enqueue(w.Val())
			}
		}
	}
}

func (b *bfs) HasPathTo(v int) bool {
	return b.Marked[v]
}

func (b *bfs) PathTo(v int) []int {
	path := []int{}
	if !b.HasPathTo(v) {
		return path
	}
	for x := v; x != b.s; x = b.EdgeTo[x] {
		path = append(path, x)
	}
	path = append(path, b.s)
	return path
}
