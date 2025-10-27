package snippets

import (
	"fmt"
)

// 2_5-2_8
func MaxSubsequenceSum_CubicAlgorithm(a []int) int {
	n := len(a)
	maxSum := 0
	for i := range n {
		for j := i; j < n; j++ {
			thisSum := 0
			for k := i; k <= j; k++ {
				thisSum += a[k]
			}
			if thisSum > maxSum {
				maxSum = thisSum
			}
		}
	}
	return maxSum
}

func MaxSubsequenceSum_QuadraticAlgorithm(a []int) int {
	n := len(a)
	maxSum := 0
	for i := range n {
		thisSum := 0
		for j := i; j < n; j++ {
			thisSum += a[j]
			if thisSum > maxSum {
				maxSum = thisSum
			}
		}
	}
	return maxSum
}

func maxSubSum(a []int, left, right int) int {
	if left == right {
		if a[left] > 0 {
			return a[left]
		} else {
			return 0
		}
	}

	center := (left + right) / 2
	maxLeftSum := maxSubSum(a, left, center)
	maxRightSum := maxSubSum(a, center+1, right)

	maxLeftBorderSum := 0
	leftBorderSum := 0
	for i := center; i >= left; i-- {
		leftBorderSum += a[i]
		if leftBorderSum > maxLeftBorderSum {
			maxLeftBorderSum = leftBorderSum
		}
	}

	maxRightBorderSum := 0
	rightBorderSum := 0
	for i := center + 1; i <= right; i++ {
		rightBorderSum += a[i]
		if rightBorderSum > maxRightBorderSum {
			maxRightBorderSum = rightBorderSum
		}
	}

	return max(max(maxLeftSum, maxRightSum), maxLeftBorderSum+maxRightBorderSum)
}

func MaxSubsequenceSum_NlogNAlgorithm(a []int) int {
	return maxSubSum(a, 0, len(a)-1)
}

func MaxSubsequenceSum_LinearAlgorithm(a []int) int {
	n := len(a)
	maxSum := 0
	thisSum := 0
	for j := range n {
		thisSum += a[j]
		if thisSum > maxSum {
			maxSum = thisSum
		} else if thisSum < 0 {
			thisSum = 0
		}
	}
	return maxSum
}

// 2_9
func BinarySearch(a []int, x int) int {
	n := len(a)
	low := 0
	high := n - 1
	for low <= high {
		mid := (low + high) / 2
		if a[mid] < x {
			low = mid + 1
		} else if a[mid] > x {
			high = mid - 1
		} else {
			return mid
		}
	}
	return -1
}

// 2_10
func Gcd(m, n uint) uint {
	var rem uint
	for n > 0 {
		rem = m % n
		m = n
		n = rem
	}
	return m
}

// 2_11
func IsEven(n uint) bool {
	return n%2 == 0
}
func Pow(x int, n uint) int {
	if n == 0 {
		return 1
	}
	if n == 1 {
		return x
	}
	if IsEven(n) {
		return Pow(x*x, n/2)
	} else {
		return Pow(x*x, n/2) * x
	}
}

func Ch2() {
	a := []int{4, -3, 5, -2, -1, 2, 6, -2}
	// 2_5-2_9
	fmt.Printf("Maxsum = %d\n", MaxSubsequenceSum_CubicAlgorithm(a))
	fmt.Printf("Maxsum = %d\n", MaxSubsequenceSum_QuadraticAlgorithm(a))
	fmt.Printf("Maxsum = %d\n", MaxSubsequenceSum_NlogNAlgorithm(a))
	fmt.Printf("Maxsum = %d\n", MaxSubsequenceSum_LinearAlgorithm(a))

	// 2_9
	a = []int{1, 3, 5, 7, 9, 13, 15}
	for i := range 20 {
		fmt.Printf("BinarySearch of %d returns %d\n",
			i, BinarySearch(a, i))
	}

	// 2_10
	fmt.Printf("Gcd( 45, 35 ) = %d\n", Gcd(45, 35))
	fmt.Printf("Gcd( 1989, 1590 ) = %d\n", Gcd(1989, 1590))

	// 2_11
	fmt.Printf("2^21 = %d\n", Pow(2, 21))
}
