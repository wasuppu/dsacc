package hashsep

import "errors"

const MinTableSize = 10

type Node[T comparable] struct {
	Val  T
	next *Node[T]
}

type List *Node[int]

type HashTbl struct {
	TableSize int
	list      []List
}

func New(tableSize int) (*HashTbl, error) {
	if tableSize < MinTableSize {
		return nil, errors.New("table size too small")
	}

	h := &HashTbl{}
	h.TableSize = nextPrime(tableSize)

	h.list = make([]List, h.TableSize)
	for i := range h.TableSize {
		h.list[i] = &Node[int]{}
	}

	return h, nil
}

func (h *HashTbl) Find(key int) *Node[int] {
	l := h.list[hash(key, h.TableSize)]
	p := l.next
	for p != nil && p.Val != key {
		p = p.next
	}
	return p
}

func (h *HashTbl) Insert(key int) {
	pos := h.Find(key)

	if pos == nil {
		l := h.list[hash(key, h.TableSize)]
		n := &Node[int]{key, l.next}
		l.next = n
	}
}

func (h *HashTbl) Destroy() {
	for i := range h.TableSize {
		p := h.list[i]

		for p != nil {
			t := p.next
			p = nil
			p = t
		}
	}
	h.list = make([]List, 0)
}

func hash(key int, tableSize int) int {
	return key % tableSize
}

func nextPrime(N int) int {
	if N%2 == 0 {
		N++
	}

	for {
		isPrime := true
		for i := 3; i*i <= N; i += 2 {
			if N%i == 0 {
				isPrime = false
				break
			}
		}
		if isPrime {
			return N
		}
		N += 2
	}
}
