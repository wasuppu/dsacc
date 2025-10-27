package hashquad

import "errors"

const MinTableSize = 10

type EntryKind int

const (
	Legitimate EntryKind = iota
	Empty
	Deleted
)

type HashEntry struct {
	Val  int
	Kind EntryKind
}

type HashTbl struct {
	TableSize int
	list      []*HashEntry
}

func New(tableSize int) (*HashTbl, error) {
	if tableSize < MinTableSize {
		return nil, errors.New("table size too small")
	}

	h := &HashTbl{}
	h.TableSize = nextPrime(tableSize)

	h.list = make([]*HashEntry, h.TableSize)
	for i := range h.TableSize {
		h.list[i] = &HashEntry{Kind: Empty}
	}

	return h, nil
}

func hash(key int, tableSize int) int {
	return key % tableSize
}

func (h *HashTbl) Find(key int) int {
	collisionNum := 0
	currentPos := hash(key, h.TableSize)
	for h.list[currentPos].Kind != Empty && h.list[currentPos].Val != key {
		collisionNum++
		currentPos += 2*collisionNum - 1
		if currentPos >= h.TableSize {
			currentPos -= h.TableSize
		}
	}
	return currentPos
}

func (h *HashTbl) Insert(key int) {
	pos := h.Find(key)

	if h.list[pos].Kind != Legitimate {
		h.list[pos].Kind = Legitimate
		h.list[pos].Val = key
	}
}

func (h *HashTbl) Rehash() *HashTbl {
	var err error
	oldSize := h.TableSize
	oldList := h.list
	h, err = New(2 * oldSize)
	if err != nil {
		panic(err)
	}

	for i := range oldSize {
		if oldList[i].Kind == Legitimate {
			h.Insert(oldList[i].Val)
		}
	}

	return h
}

func (h *HashTbl) Retrieve(p int) int {
	return h.list[p].Val
}

func (h *HashTbl) Destroy() {
	h.list = make([]*HashEntry, 0)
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
