package digraph

import (
	"fmt"
	"testing"
)

func TestDigraph(t *testing.T) {
	g := New(13, 22, [][2]int{
		{4, 2},
		{2, 3},
		{3, 2},
		{6, 0},
		{0, 1},
		{2, 0},
		{11, 12},
		{12, 9},
		{9, 10},
		{9, 11},
		{8, 9},
		{10, 12},
		{11, 4},
		{4, 3},
		{3, 5},
		{7, 8},
		{8, 7},
		{5, 4},
		{0, 5},
		{6, 4},
		{6, 9},
		{7, 6},
	}...)

	fmt.Println(g)

	sources := []int{1, 2, 6}

	reachable := DFS(g, sources...)

	for i := range g.V {
		if reachable.Marked[i] {
			fmt.Printf("%d ", i)
		}
	}
	fmt.Println()
}
