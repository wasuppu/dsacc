package matrix

import (
	"fmt"
	"testing"
)

func TestMatrix(t *testing.T) {
	a := Matrix{{1, 2}, {3, 4}}

	c := a.Mul(a)
	fmt.Printf("%6.2f %6.2f\n%6.2f %6.2f\n", c[0][0], c[0][1],
		c[1][0], c[1][1])
}
