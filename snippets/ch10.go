package snippets

import (
	"fmt"
	"math"
	"math/rand"
)

// 10_40
func Fib(n int) int {
	if n <= 1 {
		return 1
	} else {
		return Fib(n-1) + Fib(n-2)
	}
}

func Fibonacci(n int) int {
	if n <= 1 {
		return 1
	}

	last := 1
	nextToLast := 1
	var answer int
	for i := 2; i <= n; i++ {
		answer = last + nextToLast
		nextToLast = last
		last = answer
	}

	return answer
}

// 10_43
func Eval(n int) float64 {
	if n == 0 {
		return 1.0
	} else {
		sum := 0.0
		for i := range n {
			sum += Eval(i)
		}
		return 2.0*sum/float64(n) + float64(n)
	}
}

// 10_45
func Eval2(n int) float64 {
	c := make([]float64, n+1)
	c[0] = 1.0
	for i := 1; i <= n; i++ {
		sum := 0.0
		for j := range i {
			sum += c[j]
		}
		c[i] = 2.0*sum/float64(i) + float64(i)
	}

	answer := c[n]
	return answer
}

// 10_46
func OptMatrix(c []int, n int) (m [5][5]int, lastChange [5][5]int) {
	for k := 1; k < n; k++ {
		for left := 1; left <= n-k; left++ {
			right := left + k
			m[left][right] = math.MaxInt
			for i := left; i < right; i++ {
				thisM := m[left][i] + m[i+1][right] +
					c[left-1]*c[i]*c[right]
				if thisM < m[left][right] {
					m[left][right] = thisM
					lastChange[left][right] = i
				}
			}
		}
	}
	return
}

// 10_53
func AllPairs(a [4][4]int, d, path *[4][4]int, n int) {
	for i := range n {
		for j := range n {
			d[i][j] = a[i][j]
			path[i][j] = -1
		}
	}

	for k := range n {
		for i := range n {
			for j := range n {
				if d[i][k]+d[k][j] < d[i][j] {
					d[i][j] = d[i][k] + d[k][j]
					path[i][j] = k
				}
			}
		}
	}
}

// 10_55
var Seed = 1

const (
	A = 48271
	M = 2147483647
	Q = (M / A)
	R = (M % A)
)

func Random() float64 {
	tmpSeed := A*(Seed%Q) - R*(Seed/Q)
	if tmpSeed >= 0 {
		Seed = tmpSeed
	} else {
		Seed = tmpSeed + M
	}
	return float64(Seed) / M
}

// 10_62
func RandInt(low, high int) int {
	return rand.Int()%(high-low+1) + low
}

func Witness(a, i, n int) int {
	if i == 0 {
		return 1
	}

	x := Witness(a, i/2, n)
	if x == 0 {
		return 0
	}

	y := (x * x) % n
	if y == 1 && x != 1 && x != n-1 {
		return 0
	}

	if i%2 != 0 {
		y = (a * y) % n
	}

	return y
}

func IsPrime(n int) bool {
	return Witness(RandInt(2, n-2), n-1, n) == 1
}

func Ch10() {
	// 10_40
	fmt.Printf("%d\n%d\n", Fib(7), Fibonacci(7))

	// 10_43
	fmt.Printf("%f\n", Eval(10))

	// 10_45
	fmt.Printf("%f\n", Eval2(10))

	// 10_46
	c := []int{50, 10, 40, 30, 5}
	m, lastChange := OptMatrix(c, 4)
	fmt.Println(m)
	fmt.Println(lastChange)

	// 10_53
	a := [4][4]int{{0, 2, -2, 2}, {1000, 0, -3, 1000},
		{4, 1000, 0, 1000}, {1000, -2, 3, 0}}
	var d, path [4][4]int
	AllPairs(a, &d, &path, 4)
	fmt.Println(d)
	fmt.Println(path)

	// 10_55
	for range 20 {
		fmt.Printf("%6f\n", Random())
	}

	// 10_62
	for i := 101; i < 200; i += 2 {
		if IsPrime(i) {
			fmt.Printf("%d is prime\n", i)
		}
	}
}
