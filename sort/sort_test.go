package sort

import (
	"fmt"
	"math/rand"
	"testing"
)

const MaxSize = 7000

func permute(a []int) {
	n := len(a)
	for i := range n {
		a[i] = i
	}
	for i := 1; i < n; i++ {
		swap(&a[i], &a[rand.Int()%(i+1)])
	}
}

func checkSort(t *testing.T, a []int) {
	for i := range len(a) {
		if a[i] != i {
			t.Fatalf("Sort fails: %d %d\n", i, a[i])
		}
	}
	fmt.Println("Check completed")
}

func TestSort(t *testing.T) {
	arr1 := make([]int, MaxSize)
	arr2 := make([]int, MaxSize)

	for i := range 10 {
		permute(arr2)

		copy(arr1, arr2)
		InsertSort(arr1)
		checkSort(t, arr1)

		copy(arr1, arr2)
		HeapSort(arr1)
		checkSort(t, arr1)

		copy(arr1, arr2)
		MergeSort(arr1)
		checkSort(t, arr1)

		copy(arr1, arr2)
		QuickSort(arr1)
		checkSort(t, arr1)

		copy(arr1, arr2)
		QSelect(arr1, MaxSize/2+1+i, 0, MaxSize-1)
		if arr1[MaxSize/2+i] != MaxSize/2+i {
			t.Fatalf("Select error: %d %d\n", MaxSize/2+i,
				arr1[MaxSize/2+i])
		} else {
			fmt.Printf("Select works\n")
		}
	}
}
