package sort

import (
	"cmp"
)

func InsertSort[T cmp.Ordered](a []T) {
	for p := 1; p < len(a); p++ {
		t := a[p]
		var j int
		for j = p; j > 0 && a[j-1] > t; j-- {
			a[j] = a[j-1]
		}
		a[j] = t
	}
}

func ShellSort[T cmp.Ordered](a []T) {
	n := len(a)
	for inc := n / 2; inc > 0; inc /= 2 {
		for i := inc; i < n; i++ {
			t := a[i]
			var j int
			for j = i; j >= inc; j -= inc {
				if t < a[j-inc] {
					a[j] = a[j-inc]
				} else {
					break
				}
			}
			a[j] = t
		}
	}
}

func swap[T cmp.Ordered](l, r *T) {
	*l, *r = *r, *l
}

func percDown[T cmp.Ordered](a []T, i, n int) {
	leftChild := func(i int) int { return 2*i + 1 }
	var t T
	var child int
	for t = a[i]; leftChild(i) < n; i = child {
		child = leftChild(i)
		if child != n-1 && a[child+1] > a[child] {
			child++
		}
		if t < a[child] {
			a[i] = a[child]
		} else {
			break
		}
	}
	a[i] = t
}

func HeapSort[T cmp.Ordered](a []T) {
	n := len(a)

	for i := n / 2; i >= 0; i-- {
		percDown(a, i, n)
	}
	for i := n - 1; i > 0; i-- {
		swap(&a[0], &a[i])
		percDown(a, 0, i)
	}
}

func merge[T cmp.Ordered](a, t []T, lpos, rpos, rend int) {
	lend := rpos - 1
	tpos := lpos
	numElements := rend - lpos + 1

	for lpos <= lend && rpos <= rend {
		if a[lpos] <= a[rpos] {
			t[tpos] = a[lpos]
			tpos++
			lpos++
		} else {
			t[tpos] = a[rpos]
			tpos++
			rpos++
		}
	}

	for lpos <= lend {
		t[tpos] = a[lpos]
		tpos++
		lpos++
	}

	for rpos <= rend {
		t[tpos] = a[rpos]
		tpos++
		rpos++
	}

	for range numElements {
		a[rend] = t[rend]
		rend--
	}
}

func mSort[T cmp.Ordered](a, t []T, left, right int) {
	if left < right {
		center := (left + right) / 2
		mSort(a, t, left, center)
		mSort(a, t, center+1, right)
		merge(a, t, left, center+1, right)
	}
}

func MergeSort[T cmp.Ordered](a []T) {
	n := len(a)

	t := make([]T, n)
	mSort(a, t, 0, n-1)
}

func median3[T cmp.Ordered](a []T, left, right int) T {
	center := (left + right) / 2

	if a[left] > a[center] {
		swap(&a[left], &a[center])
	}
	if a[left] > a[right] {
		swap(&a[left], &a[right])
	}
	if a[center] > a[right] {
		swap(&a[center], &a[right])
	}

	swap(&a[center], &a[right-1])
	return a[right-1]
}

func qSort[T cmp.Ordered](a []T, left, right int) {
	cutoff := 3
	if left+cutoff <= right {
		pivot := median3(a, left, right)
		i := left
		j := right - 1

		for {
			i++
			for a[i] < pivot {
				i++
			}
			j--
			for a[j] > pivot {
				j--
			}
			if i < j {
				swap(&a[i], &a[j])
			} else {
				break
			}
		}
		swap(&a[i], &a[right-1])

		qSort(a, left, i-1)
		qSort(a, i+1, right)
	} else {
		InsertSort(a[left : right+1])
	}
}

func QuickSort[T cmp.Ordered](a []T) {
	qSort(a, 0, len(a)-1)
}

func QSelect[T cmp.Ordered](a []T, k, left, right int) {
	cutoff := 3
	if left+cutoff <= right {
		pivot := median3(a, left, right)
		i := left
		j := right - 1

		for {
			i++
			for a[i] < pivot {
				i++
			}
			j--
			for a[j] > pivot {
				j--
			}
			if i < j {
				swap(&a[i], &a[j])
			} else {
				break
			}
		}
		swap(&a[i], &a[right-1])

		if k <= i {
			QSelect(a, k, left, i-1)
		} else if k > i+1 {
			QSelect(a, k, i+1, right)
		}
	} else {
		InsertSort(a[left : right+1])
	}
}
