package binaryheap

import "errors"

const (
	MinPQSize = 10
	MinData   = -32767
)

type BinHeap struct {
	Capacity int
	Size     int
	Elements []int
}

func New(maxElements int) (*BinHeap, error) {
	h := &BinHeap{}

	if maxElements < MinPQSize {
		return nil, errors.New("priority queue size is too small")
	}

	h.Elements = make([]int, maxElements+1)
	h.Capacity = maxElements
	h.Size = 0
	h.Elements[0] = MinData

	return h, nil
}

func (h *BinHeap) MakeEmpty() {
	h.Size = 0
	h.Elements = make([]int, 0)
}

func (h *BinHeap) IsEmpty() bool {
	return h.Size == 0
}

func (h *BinHeap) IsFull() bool {
	return h.Size == h.Capacity
}

func (h *BinHeap) Insert(x int) error {
	if h.IsFull() {
		return errors.New("priority queue is full")
	}

	h.Size++
	var i int
	for i = h.Size; h.Elements[i/2] > x; i /= 2 {
		h.Elements[i] = h.Elements[i/2]
	}
	h.Elements[i] = x
	return nil
}

func (h *BinHeap) FindMin() int {
	if !h.IsEmpty() {
		return h.Elements[1]
	}
	return h.Elements[0]
}

func (h *BinHeap) DeleteMin() int {
	if h.IsEmpty() {
		return h.Elements[0]
	}

	minElement := h.Elements[1]
	lastElement := h.Elements[h.Size]
	h.Size--

	child := 0
	var i int
	for i = 1; i*2 <= h.Size; i = child {
		child = i * 2
		if child != h.Size && h.Elements[child+1] < h.Elements[child] {
			child++
		}

		if lastElement > h.Elements[child] {
			h.Elements[i] = h.Elements[child]
		} else {
			break
		}
	}
	h.Elements[i] = lastElement
	return minElement
}
