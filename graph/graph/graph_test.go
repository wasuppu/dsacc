package graph

import (
	"dsaac/bag"
	"fmt"
	"testing"
)

func travel(b *bag.Bag[int]) {
	for w := b.Iterator(); w.HasNext(); w.Next() {
		fmt.Printf("%d ", w.Val())
	}
	fmt.Println()
}

func TestGraph(t *testing.T) {
	g := New(13, 13, [][2]int{
		{0, 5},
		{4, 3},
		{0, 1},
		{9, 12},
		{6, 4},
		{5, 4},
		{0, 2},
		{11, 12},
		{9, 10},
		{0, 6},
		{7, 8},
		{9, 11},
		{5, 3},
	})

	fmt.Println(g)

	travel(g.adj[0])

	reachable := DFS(g, 0)
	// reachable := BFS(g, 0)

	fmt.Println(reachable.HasPathTo(0))
	fmt.Println(reachable.PathTo(3))

	for i := range g.V {
		if reachable.Marked[i] {
			fmt.Printf("%d ", i)
		}
	}
	if reachable.Count != g.V {
		fmt.Printf("NOT ")
	}
	fmt.Println("connected")
}
