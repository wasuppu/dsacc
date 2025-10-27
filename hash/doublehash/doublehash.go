package doublehash

import (
	"math"
)

const MinTableSize = 10

const HT_PRIME_1 = 151
const HT_PRIME_2 = 163

const HIGH_WATERMARK = 70
const LOW_WATERMARK = 10

var HT_DELETED_ITEM = HashEntry{}

type HashEntry struct {
	Key string
	Val any
}

type HashMap struct {
	items     []*HashEntry
	sizeIndex int
	size      int
	count     int
}

func NewSized(sizeIndex int) *HashMap {
	h := &HashMap{sizeIndex: sizeIndex}
	baseSize := 50 << sizeIndex
	h.size = nextPrime(baseSize)
	h.items = make([]*HashEntry, h.size)
	return h
}

func New() *HashMap {
	return NewSized(0)
}

func (h *HashMap) Insert(key string, value any) {
	load := (h.count * 1000) / h.size
	if load > HIGH_WATERMARK {
		h.resize(1)
	}
	item := &HashEntry{key, value}

	index := doubleHash([]byte(item.Key), h.size, 0)
	curItem := h.items[index]
	i := 1
	for curItem != nil && curItem != &HT_DELETED_ITEM {
		if curItem.Key == key {
			h.items[index] = item
			return
		}
		index = doubleHash([]byte(item.Key), h.size, i)
		curItem = h.items[index]
		i++
	}

	h.items[index] = item
	h.count++
}

func (h *HashMap) Search(key string) any {
	index := doubleHash([]byte(key), h.size, 0)
	item := h.items[index]
	i := 1
	for item != nil && item != &HT_DELETED_ITEM {
		if item.Key == key {
			return item.Val
		}
		index = doubleHash([]byte(key), h.size, i)
		item = h.items[index]
		i++
	}
	return nil
}

func (h *HashMap) Delete(key string) {
	load := h.count * 100 / h.size
	if load < LOW_WATERMARK {
		h.resize(-1)
	}

	index := doubleHash([]byte(key), h.size, 0)
	item := h.items[index]
	i := 1
	for item != nil && item != &HT_DELETED_ITEM {
		if item.Key == key {
			h.items[index] = &HT_DELETED_ITEM
		}
		index = doubleHash([]byte(key), h.size, i)
		item = h.items[index]
		i++
	}
	h.count--
}

func (h *HashMap) resize(direction int) {
	newSizeIndex := h.sizeIndex + direction
	if newSizeIndex < 0 {
		return
	}

	newh := NewSized(newSizeIndex)
	for i := range h.size {
		item := h.items[i]
		if item != nil && item != &HT_DELETED_ITEM {
			newh.Insert(item.Key, item.Val)
		}
	}

	h.sizeIndex = newh.sizeIndex
	h.count = newh.count
	h.size, newh.size = newh.size, h.size
	h.items, newh.items = newh.items, h.items
	newh.Destroy()
}

func (h *HashMap) Destroy() {
	h.size = 0
	h.items = make([]*HashEntry, 0)
}

func genericHash(key []byte, a, m int) int {
	l := len(key)
	h := int64(0)
	for i := range l {
		h += int64(math.Pow(float64(a), float64(l-(i+1)))) * int64(key[i])
		h = h % int64(m)
	}
	return int(h)
}

func doubleHash(key []byte, numBuckets, attempt int) int {
	hasha := genericHash(key, HT_PRIME_1, numBuckets)
	hashb := genericHash(key, HT_PRIME_1, numBuckets)
	return (hasha + (attempt * (hashb + 1))) % numBuckets
}

func isPrime(x int) bool {
	if x < 2 {
		return false
	}
	if x < 4 {
		return true
	}
	if x%2 == 0 {
		return false
	}
	for i := 3; i < int(math.Floor(math.Sqrt(float64(x)))); i += 2 {
		if x%i == 0 {
			return false
		}
	}
	return true
}

func nextPrime(x int) int {
	for !isPrime(x) {
		x++
	}
	return x
}
