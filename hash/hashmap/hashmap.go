package hashmap

import (
	"bytes"
	"hash/fnv"
)

// Initial hash bucket size
const INIT_SIZE = 16

// Rehash if the usage exceeds 70%.
const HIGH_WATERMARK = 70

// We'll keep the usage below 50% after rehashing.
const LOW_WATERMARK = 50

// Represents a deleted hash entry
var TOMBSTONE = []byte{0xFF, 0xFF, 0xFF, 0xFF}

type HashEntry[T any] struct {
	key    []byte
	keylen int
	val    T
}

func (ent *HashEntry[T]) match(key []byte, keylen int) bool {
	return ent.key != nil && !bytes.Equal(ent.key, TOMBSTONE) &&
		ent.keylen == keylen && bytes.Equal(ent.key, key)
}

type HashMap[T any] struct {
	buckets  []HashEntry[T]
	capacity int
	used     int
}

func New[T any]() *HashMap[T] {
	m := HashMap[T]{}
	m.buckets = make([]HashEntry[T], INIT_SIZE)
	m.capacity = INIT_SIZE
	return &m
}

func fnvHash(key []byte) uint64 {
	h := fnv.New64a()
	h.Write(key)
	return h.Sum64()
}

// Make room for new entires in a given hashmap by removing
// tombstones and possibly extending the bucket size.
func (m *HashMap[T]) rehash() {
	// Compute the size of the new hashmap.
	nkeys := 0
	for i := 0; i < m.capacity; i++ {
		if m.buckets[i].key != nil && !bytes.Equal(m.buckets[i].key, TOMBSTONE) {
			nkeys++
		}
	}

	cap := m.capacity
	for (nkeys*100)/cap >= LOW_WATERMARK {
		cap *= 2
	}
	assert(cap > 0)

	// Create a new hashmap and copy all key-values.
	m2 := HashMap[T]{
		buckets:  make([]HashEntry[T], cap),
		capacity: cap,
	}

	for i := 0; i < m.capacity; i++ {
		ent := m.buckets[i]
		if ent.key != nil && !bytes.Equal(ent.key, TOMBSTONE) {
			m2.insert(ent.key, ent.keylen, ent.val)
		}
	}

	assert(m2.used == nkeys)
	*m = m2
}

func (m *HashMap[T]) getOrInsertEntry(key []byte, keylen int) *HashEntry[T] {
	if (m.used*100)/m.capacity >= HIGH_WATERMARK {
		m.rehash()
	}

	hash := fnvHash(key)

	for i := 0; i < m.capacity; i++ {
		ent := &m.buckets[(abs(int(hash))+i)%m.capacity]

		if ent.match(key, keylen) {
			return ent
		}

		if bytes.Equal(ent.key, TOMBSTONE) {
			ent.key = key
			ent.keylen = keylen
			return ent
		}

		if ent.key == nil {
			ent.key = key
			ent.keylen = keylen
			m.used++
			return ent
		}
	}
	unreachable()
	return nil
}

func (m *HashMap[T]) insert(key []byte, keylen int, val T) {
	ent := m.getOrInsertEntry([]byte(key), len(key))
	ent.val = val
}

func (m *HashMap[T]) Insert(key string, val T) {
	m.insert([]byte(key), len(key), val)
}

func (m *HashMap[T]) getEntry(key []byte, keylen int) *HashEntry[T] {
	if m.buckets == nil {
		return nil
	}

	hash := fnvHash(key)

	for i := 0; i < m.capacity; i++ {
		ent := &m.buckets[(abs(int(hash))+i)%m.capacity]
		if ent.match(key, keylen) {
			return ent
		}
		if ent.key == nil {
			return nil
		}
	}
	unreachable()
	return nil
}

func (m *HashMap[T]) Find(key string) (T, bool) {
	return m.find([]byte(key), len(key))
}

func (m *HashMap[T]) find(key []byte, keylen int) (T, bool) {
	ent := m.getEntry(key, keylen)
	if ent != nil {
		return ent.val, true
	}
	return *new(T), false
}

func (m *HashMap[T]) Delete(key string) {
	m.delete([]byte(key), len(key))
}

func (m *HashMap[T]) delete(key []byte, keylen int) {
	ent := m.getEntry(key, keylen)
	if ent != nil {
		ent.key = TOMBSTONE
	}
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
