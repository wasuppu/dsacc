package snippets

import "fmt"

// 1_2
func F(x int) int {
	if x == 0 {
		return 0
	} else {
		return 2*F(x-1) + x*x
	}
}

// 1_3
func Bad(n int) int {
	if n == 0 {
		return 0
	} else {
		return Bad(n/3+1) + n - 1
	}
}
func PrintDigit(ch uint) {
	fmt.Printf("%c", ch+'0')
}

// 1_4
func PrintOut(n uint) {
	if n >= 10 {
		PrintOut(n / 10)
	}
	PrintDigit(n % 10)
}

func Ch1() {
	// 1_2
	fmt.Printf("F(5) = %d\n", F(5))

	// 1_3
	fmt.Printf("Bad is infinite recursion\n")

	// 1_4
	PrintOut(1369)
	fmt.Println()
}
